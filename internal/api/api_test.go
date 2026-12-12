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
	"time"

	"github.com/cecobbb/homedocs/internal/config"
	"github.com/cecobbb/homedocs/internal/db"
	"github.com/cecobbb/homedocs/internal/models"
	"github.com/cecobbb/homedocs/internal/repo"
	"github.com/cecobbb/homedocs/internal/storage"
	"golang.org/x/oauth2"
)

type testEnv struct {
	ts     *httptest.Server
	client *http.Client
	repo   *repo.Repo
}

func newTestEnv(t *testing.T, gd *storage.GDriveManager) *testEnv {
	t.Helper()
	dir := t.TempDir()
	sqlDB, err := db.Open(filepath.Join(dir, "api.db"))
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
		SecretKey:      bytes.Repeat([]byte{0x2a}, 32),
		MaxUploadBytes: 2 * 1024 * 1024,
	}

	if gd == nil {
		gd = storage.NewGDriveManager(storage.GDriveConfig{
			SecretKey: cfg.SecretKey,
			Repo:      r,
		})
	}
	sr := storage.NewRouter(local, gd, r)

	fakeDist := fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html><html><body>HomeDocs SPA</body></html>")},
		"assets/app.js":     {Data: []byte("console.log('ok')")},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewServer(cfg, r, sr, gd, fakeDist, logger)
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar: jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return &testEnv{ts: ts, client: client, repo: r}
}

func (e *testEnv) doJSON(t *testing.T, method, path string, body any, withCSRF bool) *http.Response {
	t.Helper()
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, buf)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if withCSRF {
		req.Header.Set("X-Requested-With", "HomeDocs")
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("Do %s %s: %v", method, path, err)
	}
	return resp
}

func TestEndToEndAuthItemsAttachmentsAndSPA(t *testing.T) {
	e := newTestEnv(t, nil)

	// 1. Health & SPA fallback
	res := e.doJSON(t, "GET", "/api/v1/health", nil, false)
	if res.StatusCode != 200 {
		t.Fatalf("health status = %d", res.StatusCode)
	}
	_ = res.Body.Close()

	spaRes := e.doJSON(t, "GET", "/items/some-route", nil, false)
	spaBody, _ := io.ReadAll(spaRes.Body)
	_ = spaRes.Body.Close()
	if spaRes.StatusCode != 200 || !strings.Contains(string(spaBody), "HomeDocs SPA") {
		t.Fatalf("expected SPA fallback, got %d %q", spaRes.StatusCode, string(spaBody))
	}

	api404 := e.doJSON(t, "GET", "/api/v1/nonexistent", nil, false)
	_ = api404.Body.Close()
	if api404.StatusCode != 404 {
		t.Fatalf("expected 404 for unknown api route, got %d", api404.StatusCode)
	}

	// 2. Unauthenticated request blocked
	unauth := e.doJSON(t, "GET", "/api/v1/dashboard", nil, false)
	_ = unauth.Body.Close()
	if unauth.StatusCode != 401 {
		t.Fatalf("expected 401 unauthenticated, got %d", unauth.StatusCode)
	}

	// 3. CSRF header enforced
	noCSRF := e.doJSON(t, "POST", "/api/v1/auth/setup", map[string]string{
		"username": "homeuser",
		"password": "supersecretpassword",
	}, false)
	_ = noCSRF.Body.Close()
	if noCSRF.StatusCode != 403 {
		t.Fatalf("expected 403 without CSRF header, got %d", noCSRF.StatusCode)
	}

	// 4. First-run setup succeeds, second setup fails with 409
	setupRes := e.doJSON(t, "POST", "/api/v1/auth/setup", map[string]string{
		"username": "homeuser",
		"password": "supersecretpassword",
	}, true)
	_ = setupRes.Body.Close()
	if setupRes.StatusCode != 201 {
		t.Fatalf("expected 201 setup, got %d", setupRes.StatusCode)
	}

	dupSetup := e.doJSON(t, "POST", "/api/v1/auth/setup", map[string]string{
		"username": "hacker",
		"password": "supersecretpassword",
	}, true)
	_ = dupSetup.Body.Close()
	if dupSetup.StatusCode != 409 {
		t.Fatalf("expected 409 duplicate setup, got %d", dupSetup.StatusCode)
	}

	// 5. Create document expiring soon with custom warning override
	soonDate := time.Now().UTC().AddDate(0, 0, 20).Format("2006-01-02")
	createDoc := e.doJSON(t, "POST", "/api/v1/items", map[string]any{
		"type":        "document",
		"title":       "Household Passport",
		"expiresAt":   soonDate,
		"warningDays": []int{60, 30, 7},
		"issuer":      "Gov Office",
		"docNumber":   "P-112233",
		"tags":        []string{"travel", "id"},
	}, true)
	rawDocBytes, err := io.ReadAll(createDoc.Body)
	_ = createDoc.Body.Close()
	if err != nil {
		t.Fatalf("read doc body: %v", err)
	}
	if !strings.Contains(string(rawDocBytes), `"attachments":[]`) {
		t.Fatalf("expected empty attachments array in JSON, got %s", string(rawDocBytes))
	}
	var doc models.Item
	if err := json.Unmarshal(rawDocBytes, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if createDoc.StatusCode != 201 || doc.ComputedStatus != models.ComputedStatusExpiringSoon {
		t.Fatalf("unexpected created doc: status=%d item=%+v", createDoc.StatusCode, doc)
	}

	// 6. Upload PNG attachment (valid) and reject blocked HTML upload
	var blockedBuf bytes.Buffer
	mwBad := multipart.NewWriter(&blockedBuf)
	fwBad, _ := mwBad.CreateFormFile("file", "evil.html")
	_, _ = fwBad.Write([]byte("<script>alert(1)</script>"))
	_ = mwBad.Close()
	reqBad, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/items/"+doc.ID+"/attachments", &blockedBuf)
	reqBad.Header.Set("Content-Type", mwBad.FormDataContentType())
	reqBad.Header.Set("X-Requested-With", "HomeDocs")
	resBad, _ := e.client.Do(reqBad)
	_ = resBad.Body.Close()
	if resBad.StatusCode != 400 {
		t.Fatalf("expected 400 for blocked .html upload, got %d", resBad.StatusCode)
	}

	var goodBuf bytes.Buffer
	mwGood := multipart.NewWriter(&goodBuf)
	fwGood, _ := mwGood.CreateFormFile("file", "scan.png")
	// Valid minimal PNG magic header + bytes
	_, _ = fwGood.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDRfake-png-body"))
	_ = mwGood.Close()
	reqGood, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/items/"+doc.ID+"/attachments", &goodBuf)
	reqGood.Header.Set("Content-Type", mwGood.FormDataContentType())
	reqGood.Header.Set("X-Requested-With", "HomeDocs")
	resGood, err := e.client.Do(reqGood)
	if err != nil {
		t.Fatalf("upload png: %v", err)
	}
	var att models.Attachment
	_ = json.NewDecoder(resGood.Body).Decode(&att)
	_ = resGood.Body.Close()
	if resGood.StatusCode != 201 || att.MimeType != "image/png" {
		t.Fatalf("unexpected upload response: %d %+v", resGood.StatusCode, att)
	}
	expectedPrefix := "Household-Passport_" + time.Now().UTC().Format("2006-01-02") + "_"
	if !strings.HasPrefix(att.FileName, expectedPrefix) || !strings.HasSuffix(att.FileName, ".png") {
		t.Fatalf("expected formatted attachment filename with prefix %q and .png suffix, got %q", expectedPrefix, att.FileName)
	}

	// Preview attachment inline
	prevRes := e.doJSON(t, "GET", "/api/v1/attachments/"+att.ID+"/content", nil, false)
	prevBytes, _ := io.ReadAll(prevRes.Body)
	_ = prevRes.Body.Close()
	if prevRes.StatusCode != 200 || prevRes.Header.Get("Content-Security-Policy") == "" || !strings.Contains(string(prevBytes), "IHDR") {
		t.Fatalf("unexpected preview response: %d csp=%q", prevRes.StatusCode, prevRes.Header.Get("Content-Security-Policy"))
	}

	// 7. Renew item workflow
	newExp := time.Now().UTC().AddDate(5, 0, 0).Format("2006-01-02")
	renewRes := e.doJSON(t, "POST", "/api/v1/items/"+doc.ID+"/renew", map[string]any{
		"type":        "document",
		"title":       "Household Passport (Renewed)",
		"expiresAt":   newExp,
		"warningDays": []int{90, 30, 7},
		"tags":        []string{"travel"},
	}, true)
	var renewed models.Item
	_ = json.NewDecoder(renewRes.Body).Decode(&renewed)
	_ = renewRes.Body.Close()
	if renewRes.StatusCode != 201 || renewed.RenewedFrom == nil || renewed.RenewedFrom.ID != doc.ID {
		t.Fatalf("unexpected renew response: %d %+v", renewRes.StatusCode, renewed)
	}

	// 8. Settings & Categories
	catRes := e.doJSON(t, "POST", "/api/v1/categories", map[string]string{
		"name":     "Pets & Vet",
		"itemType": "document",
		"color":    "#ec4899",
	}, true)
	_ = catRes.Body.Close()
	if catRes.StatusCode != 201 {
		t.Fatalf("expected 201 create category, got %d", catRes.StatusCode)
	}

	setRes := e.doJSON(t, "PUT", "/api/v1/settings", map[string]any{
		"defaultWarningDays": []int{45, 14, 3},
		"defaultCurrency":    "EUR",
		"timezone":           "Europe/Sofia",
	}, true)
	_ = setRes.Body.Close()
	if setRes.StatusCode != 200 {
		t.Fatalf("expected 200 update settings, got %d", setRes.StatusCode)
	}

	// 9. Dashboard check
	dashRes := e.doJSON(t, "GET", "/api/v1/dashboard", nil, false)
	var dash models.DashboardResponse
	_ = json.NewDecoder(dashRes.Body).Decode(&dash)
	_ = dashRes.Body.Close()
	if dashRes.StatusCode != 200 || dash.Summary.Archived != 1 || dash.Summary.TotalActive != 1 {
		t.Fatalf("unexpected dashboard: %d %+v", dashRes.StatusCode, dash.Summary)
	}

	// 10. Logout clears session
	outRes := e.doJSON(t, "POST", "/api/v1/auth/logout", nil, true)
	_ = outRes.Body.Close()
	if outRes.StatusCode != 200 {
		t.Fatalf("logout status = %d", outRes.StatusCode)
	}
	afterOut := e.doJSON(t, "GET", "/api/v1/dashboard", nil, false)
	_ = afterOut.Body.Close()
	if afterOut.StatusCode != 401 {
		t.Fatalf("expected 401 after logout, got %d", afterOut.StatusCode)
	}
}

func TestGDriveOAuthEndpointFlow(t *testing.T) {
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "tok1",
				"refresh_token": "ref1",
				"token_type":    "Bearer",
				"expires_in":    3600,
			})
		case "/drive/v3/about":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"user": map[string]any{"emailAddress": "me@gmail.com"},
			})
		case "/drive/v3/files":
			if r.Method == http.MethodGet {
				_ = json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "folder_1"})
		}
	}))
	defer oauthSrv.Close()

	// Setup environment first so we have repo for GDriveManager
	e := newTestEnv(t, nil)
	gd := storage.NewGDriveManager(storage.GDriveConfig{
		ClientID:     "cid",
		ClientSecret: "csec",
		RedirectURL:  e.ts.URL + "/api/v1/gdrive/callback",
		SecretKey:    bytes.Repeat([]byte{0x2a}, 32),
		Repo:         e.repo,
		Endpoint: &oauth2.Endpoint{
			AuthURL:  oauthSrv.URL + "/oauth/auth",
			TokenURL: oauthSrv.URL + "/oauth/token",
		},
		DriveBaseURL: oauthSrv.URL + "/drive/v3/",
		HTTPClient:   oauthSrv.Client(),
	})
	e2 := newTestEnv(t, gd)
	// Re-point gd repo to e2.repo so settings match e2's DB
	gd2 := storage.NewGDriveManager(storage.GDriveConfig{
		ClientID:     "cid",
		ClientSecret: "csec",
		RedirectURL:  e2.ts.URL + "/api/v1/gdrive/callback",
		SecretKey:    bytes.Repeat([]byte{0x2a}, 32),
		Repo:         e2.repo,
		Endpoint: &oauth2.Endpoint{
			AuthURL:  oauthSrv.URL + "/oauth/auth",
			TokenURL: oauthSrv.URL + "/oauth/token",
		},
		DriveBaseURL: oauthSrv.URL + "/drive/v3/",
		HTTPClient:   oauthSrv.Client(),
	})
	e3 := newTestEnv(t, gd2)

	setupRes := e3.doJSON(t, "POST", "/api/v1/auth/setup", map[string]string{
		"username": "homeuser",
		"password": "supersecretpassword",
	}, true)
	_ = setupRes.Body.Close()

	authURLRes := e3.doJSON(t, "GET", "/api/v1/gdrive/auth-url", nil, false)
	var urlObj struct {
		URL string `json:"url"`
	}
	_ = json.NewDecoder(authURLRes.Body).Decode(&urlObj)
	_ = authURLRes.Body.Close()
	if authURLRes.StatusCode != 200 || !strings.Contains(urlObj.URL, "state=") {
		t.Fatalf("auth-url failed: %d %+v", authURLRes.StatusCode, urlObj)
	}

	// Extract state query param and invoke callback
	parts := strings.Split(urlObj.URL, "state=")
	state := strings.Split(parts[1], "&")[0]
	cbRes := e3.doJSON(t, "GET", "/api/v1/gdrive/callback?code=code123&state="+state, nil, false)
	_ = cbRes.Body.Close()
	if cbRes.StatusCode != http.StatusFound || !strings.Contains(cbRes.Header.Get("Location"), "gdrive=connected") {
		t.Fatalf("callback failed: status=%d location=%q", cbRes.StatusCode, cbRes.Header.Get("Location"))
	}

	stRes := e3.doJSON(t, "GET", "/api/v1/gdrive/status", nil, false)
	var st models.GDriveStatus
	_ = json.NewDecoder(stRes.Body).Decode(&st)
	_ = stRes.Body.Close()
	if !st.Connected || st.Email != "me@gmail.com" {
		t.Fatalf("expected connected gdrive status, got %+v", st)
	}
}
