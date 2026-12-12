package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cecobbb/homedocs/internal/config"
	"github.com/cecobbb/homedocs/internal/db"
	"github.com/cecobbb/homedocs/internal/repo"
	"github.com/cecobbb/homedocs/internal/storage"
)

func newScanTestEnv(t *testing.T, apiKey, geminiBaseURL string) *testEnv {
	t.Helper()
	dir := t.TempDir()
	sqlDB, err := db.Open(filepath.Join(dir, "scan.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	r := repo.New(sqlDB)
	local, err := storage.NewLocalStorage(filepath.Join(dir, "uploads"))
	if err != nil {
		t.Fatalf("NewLocalStorage: %v", err)
	}

	cfg := &config.Config{
		Addr:           ":0",
		DataDir:        dir,
		BaseURL:        "http://localhost:8080",
		SecretKey:      bytes.Repeat([]byte{0x2b}, 32),
		MaxUploadBytes: 2 * 1024 * 1024,
		GeminiAPIKey:   apiKey,
		GeminiModel:    "gemini-3.8-flash",
		GeminiBaseURL:  geminiBaseURL,
	}
	gd := storage.NewGDriveManager(storage.GDriveConfig{SecretKey: cfg.SecretKey, Repo: r})
	sr := storage.NewRouter(local, gd, r)
	fakeDist := fstest.MapFS{"index.html": {Data: []byte("<html></html>")}}

	handler := NewServer(cfg, r, sr, gd, fakeDist, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	jar, _ := cookiejar.New(nil)
	env := &testEnv{
		ts:     ts,
		client: &http.Client{Jar: jar},
		repo:   r,
	}

	setupRes := env.doJSON(t, "POST", "/api/v1/auth/setup", map[string]string{
		"username": "homeuser",
		"password": "supersecretpassword",
	}, true)
	_ = setupRes.Body.Close()
	if setupRes.StatusCode != 201 {
		t.Fatalf("setup status = %d", setupRes.StatusCode)
	}
	return env
}

func doMultipartScan(t *testing.T, e *testEnv, filename string, content []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = fw.Write(content)
	_ = mw.Close()

	req, err := http.NewRequest("POST", e.ts.URL+"/api/v1/scan", &buf)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Requested-With", "HomeDocs")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("client.Do: %v", err)
	}
	return resp
}

func TestScanStatusAndEndpoints(t *testing.T) {
	t.Run("scan status reports unconfigured when API key empty", func(t *testing.T) {
		e := newScanTestEnv(t, "", "")
		res := e.doJSON(t, "GET", "/api/v1/scan/status", nil, false)
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != 200 {
			t.Fatalf("status = %d, want 200", res.StatusCode)
		}
		var body struct {
			AIConfigured bool   `json:"aiConfigured"`
			Model        string `json:"model"`
		}
		_ = json.NewDecoder(res.Body).Decode(&body)
		if body.AIConfigured {
			t.Fatalf("expected aiConfigured=false")
		}

		scanRes := doMultipartScan(t, e, "doc.png", []byte("\x89PNG\r\n\x1a\nfake"))
		_ = scanRes.Body.Close()
		if scanRes.StatusCode != 503 {
			t.Fatalf("expected 503 when unconfigured, got %d", scanRes.StatusCode)
		}
	})

	t.Run("scans image and PDF via Gemini Interactions API", func(t *testing.T) {
		var capturedRequests []map[string]any
		var statusToReturn = http.StatusOK

		mockGemini := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1beta/interactions" {
				http.NotFound(w, r)
				return
			}
			if r.Header.Get("x-goog-api-key") != "test-gemini-key" {
				t.Errorf("missing or wrong x-goog-api-key: %q", r.Header.Get("x-goog-api-key"))
			}
			if r.Header.Get("Api-Revision") != "2026-05-20" {
				t.Errorf("missing or wrong Api-Revision: %q", r.Header.Get("Api-Revision"))
			}

			if statusToReturn != http.StatusOK {
				w.WriteHeader(statusToReturn)
				_, _ = w.Write([]byte(`{"error":"rate limit"}`))
				return
			}

			var reqBody map[string]any
			if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
				t.Fatalf("decode mock request: %v", err)
			}
			capturedRequests = append(capturedRequests, reqBody)

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":     "inter_1",
				"status": "completed",
				"steps": []any{
					map[string]any{
						"type": "model_output",
						"content": []any{
							map[string]any{
								"type": "text",
								"text": "```json\n{\"suggestedType\":\"document\",\"title\":\"Bulgarian Passport\",\"categoryName\":\"Identity & IDs\",\"expiresAt\":\"2031-08-20\",\"issuedAt\":\"invalid-date\",\"issuer\":\"MVR Bulgaria\",\"docNumber\":\"384920194\",\"currency\":\"bgn\",\"summary\":\"PASSPORT BGR 384920194\"}\n```",
							},
						},
					},
				},
			})
		}))
		defer mockGemini.Close()

		e := newScanTestEnv(t, "test-gemini-key", mockGemini.URL)

		// Status check
		stRes := e.doJSON(t, "GET", "/api/v1/scan/status", nil, false)
		var stBody struct {
			AIConfigured bool   `json:"aiConfigured"`
			Model        string `json:"model"`
		}
		_ = json.NewDecoder(stRes.Body).Decode(&stBody)
		_ = stRes.Body.Close()
		if !stBody.AIConfigured || stBody.Model != "gemini-3.8-flash" {
			t.Fatalf("unexpected scan status: %+v", stBody)
		}

		// PNG upload
		pngRes := doMultipartScan(t, e, "passport.png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDRfake"))
		var out aiScanResponse
		_ = json.NewDecoder(pngRes.Body).Decode(&out)
		_ = pngRes.Body.Close()
		if pngRes.StatusCode != 200 {
			t.Fatalf("png scan status = %d", pngRes.StatusCode)
		}
		if out.Title != "Bulgarian Passport" || out.CategoryName != "Identity & IDs" || out.ExpiresAt != "2031-08-20" || out.IssuedAt != "" || out.Issuer != "MVR Bulgaria" || out.Currency != "BGN" || out.Engine != "gemini" {
			t.Fatalf("unexpected extracted response: %+v", out)
		}

		if len(capturedRequests) != 1 {
			t.Fatalf("expected 1 mock call, got %d", len(capturedRequests))
		}
		if capturedRequests[0]["store"] != false {
			t.Fatalf("expected store=false, got %v", capturedRequests[0]["store"])
		}
		inputs := capturedRequests[0]["input"].([]any)
		imgBlock := inputs[1].(map[string]any)
		if imgBlock["type"] != "image" || imgBlock["resolution"] != "high" || imgBlock["mime_type"] != "image/png" {
			t.Fatalf("unexpected image block: %+v", imgBlock)
		}
		respFmt := capturedRequests[0]["response_format"].(map[string]any)
		if respFmt["mime_type"] != "application/json" {
			t.Fatalf("unexpected response_format: %+v", respFmt)
		}

		// PDF upload sends type: "document"
		pdfRes := doMultipartScan(t, e, "policy.pdf", []byte("%PDF-1.4\n%fake-pdf"))
		_ = pdfRes.Body.Close()
		if pdfRes.StatusCode != 200 {
			t.Fatalf("pdf scan status = %d", pdfRes.StatusCode)
		}
		pdfInputs := capturedRequests[1]["input"].([]any)
		pdfBlock := pdfInputs[1].(map[string]any)
		if pdfBlock["type"] != "document" || pdfBlock["mime_type"] != "application/pdf" {
			t.Fatalf("unexpected pdf block: %+v", pdfBlock)
		}

		// Blocked HTML upload -> 400
		htmlRes := doMultipartScan(t, e, "evil.html", []byte("<html><script>alert(1)</script></html>"))
		_ = htmlRes.Body.Close()
		if htmlRes.StatusCode != 400 {
			t.Fatalf("expected 400 for html file, got %d", htmlRes.StatusCode)
		}

		// Upstream 429 -> 429
		statusToReturn = http.StatusTooManyRequests
		rateRes := doMultipartScan(t, e, "retry.png", []byte("\x89PNG\r\n\x1a\nfake"))
		_ = rateRes.Body.Close()
		if rateRes.StatusCode != 429 {
			t.Fatalf("expected 429 on upstream rate limit, got %d", rateRes.StatusCode)
		}
		if !strings.Contains(out.RawText, "PASSPORT") {
			t.Fatalf("expected rawText summary preserved")
		}
	})
}
