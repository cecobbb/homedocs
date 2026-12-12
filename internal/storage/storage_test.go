package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/cecobbb/homedocs/internal/db"
	"github.com/cecobbb/homedocs/internal/models"
	"github.com/cecobbb/homedocs/internal/repo"
	"golang.org/x/oauth2"
)

func TestLocalStorageAndSanitization(t *testing.T) {
	ctx := context.Background()
	local, err := NewLocalStorage(filepath.Join(t.TempDir(), "uploads"))
	if err != nil {
		t.Fatalf("NewLocalStorage: %v", err)
	}

	res, err := local.Upload(ctx, models.ItemTypeDocument, "../../etc/passport.pdf", "application/pdf", strings.NewReader("pdf-bytes"))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if res.Backend != models.StorageBackendLocal || res.SizeBytes != 9 || strings.Contains(res.LocalPath, "..") {
		t.Fatalf("unexpected local upload result: %+v", res)
	}

	att := &models.Attachment{StorageBackend: models.StorageBackendLocal, LocalPath: res.LocalPath}
	rc, err := local.Open(ctx, att)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(got) != "pdf-bytes" {
		t.Fatalf("Open content = %q", string(got))
	}

	if err := local.Trash(ctx, att); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if _, err := local.Open(ctx, att); err == nil {
		t.Fatalf("expected error opening trashed local file")
	}
}

type mockDriveServer struct {
	mu          sync.Mutex
	folders     map[string]string // key: parent+"|"+name -> id
	files       map[string][]byte // id -> content
	trashed     map[string]bool
	nextID      int
	tokenCalls  int
	folderTrash bool
}

func newMockDriveServer() *mockDriveServer {
	return &mockDriveServer{
		folders: make(map[string]string),
		files:   make(map[string][]byte),
		trashed: make(map[string]bool),
	}
}

func (m *mockDriveServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.tokenCalls++
		n := m.tokenCalls
		m.mu.Unlock()
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access_" + string(rune('0'+n)),
			"refresh_token": "refresh_secret_1",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	})

	mux.HandleFunc("/drive/v3/about", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"user": map[string]any{"emailAddress": "household@gmail.com"},
		})
	})

	mux.HandleFunc("/drive/v3/files", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
			return
		}
		if r.Method == http.MethodPost {
			var meta struct {
				Name     string   `json:"name"`
				MimeType string   `json:"mimeType"`
				Parents  []string `json:"parents"`
			}
			_ = json.NewDecoder(r.Body).Decode(&meta)
			m.mu.Lock()
			m.nextID++
			id := "drv_id_" + string(rune('a'+m.nextID))
			if meta.MimeType == folderMimeType {
				parent := "root"
				if len(meta.Parents) > 0 {
					parent = meta.Parents[0]
				}
				m.folders[parent+"|"+meta.Name] = id
			}
			m.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":   id,
				"name": meta.Name,
			})
		}
	})

	mux.HandleFunc("/upload/drive/v3/files", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		m.mu.Lock()
		defer m.mu.Unlock()

		// Simulate folder deleted if flag enabled once
		if m.folderTrash {
			m.folderTrash = false
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{"code": 404, "message": "Folder not found"},
			})
			return
		}

		m.nextID++
		id := "file_" + string(rune('a'+m.nextID))
		// Multipart body contains metadata + payload; store raw body for open check
		m.files[id] = body
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":          id,
			"webViewLink": "https://drive.google.com/file/d/" + id + "/view",
			"size":        "12",
		})
	})

	mux.HandleFunc("/drive/v3/files/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/drive/v3/files/")
		m.mu.Lock()
		defer m.mu.Unlock()

		if r.Method == http.MethodGet {
			data, ok := m.files[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(data)
			return
		}

		if r.Method == http.MethodPatch {
			var patch struct {
				Trashed bool `json:"trashed"`
			}
			_ = json.NewDecoder(r.Body).Decode(&patch)
			m.trashed[id] = patch.Trashed
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "trashed": patch.Trashed})
		}
	})

	return mux
}

func TestGDriveUploadOpenTrashAndMigrate(t *testing.T) {
	ctx := context.Background()
	conn, err := db.Open(filepath.Join(t.TempDir(), "gdrive.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer conn.Close()
	r := repo.New(conn)

	mock := newMockDriveServer()
	srv := httptest.NewServer(mock.handler())
	defer srv.Close()

	secretKey := bytes.Repeat([]byte{0x42}, 32)
	local, err := NewLocalStorage(filepath.Join(t.TempDir(), "uploads"))
	if err != nil {
		t.Fatalf("NewLocalStorage: %v", err)
	}

	gd := NewGDriveManager(GDriveConfig{
		ClientID:     "cid",
		ClientSecret: "csec",
		RedirectURL:  "http://localhost:8080/api/v1/gdrive/callback",
		SecretKey:    secretKey,
		Repo:         r,
		Endpoint: &oauth2.Endpoint{
			AuthURL:  srv.URL + "/oauth/auth",
			TokenURL: srv.URL + "/oauth/token",
		},
		DriveBaseURL: srv.URL + "/drive/v3/",
		HTTPClient:   srv.Client(),
	})

	// Before connecting, Router falls back to local storage
	router := NewRouter(local, gd, r)
	item, err := r.CreateItem(ctx, repo.ItemInput{
		Type:  models.ItemTypeWarranty,
		Title: "Coffee Maker",
	})
	if err != nil {
		t.Fatalf("CreateItem: %v", err)
	}

	localRes, err := router.Upload(ctx, models.ItemTypeWarranty, "receipt.pdf", "application/pdf", strings.NewReader("receipt-data"))
	if err != nil {
		t.Fatalf("local fallback Upload: %v", err)
	}
	if localRes.Backend != models.StorageBackendLocal {
		t.Fatalf("expected local fallback backend, got %q", localRes.Backend)
	}
	att, err := r.CreateAttachment(ctx, repo.AttachmentInput{
		ItemID:         item.ID,
		FileName:       "receipt.pdf",
		MimeType:       "application/pdf",
		SizeBytes:      localRes.SizeBytes,
		StorageBackend: localRes.Backend,
		LocalPath:      localRes.LocalPath,
	})
	if err != nil {
		t.Fatalf("CreateAttachment: %v", err)
	}

	// Connect Google Drive via OAuth callback
	authURL, err := gd.AuthURL("state1")
	if err != nil || !strings.Contains(authURL, "drive.file") {
		t.Fatalf("AuthURL unexpected: %q err=%v", authURL, err)
	}
	email, err := gd.HandleCallback(ctx, "authcode1")
	if err != nil || email != "household@gmail.com" {
		t.Fatalf("HandleCallback email=%q err=%v", email, err)
	}

	// Verify token was stored encrypted (plaintext refresh token should not appear in DB)
	rawEnc, err := r.GetSetting(ctx, repo.SettingGDriveOAuthTokenEnc)
	if err != nil || strings.Contains(rawEnc, "refresh_secret_1") {
		t.Fatalf("expected encrypted token in DB, got %q err=%v", rawEnc, err)
	}

	// Migrate local attachment to Google Drive
	migrated, err := router.MigrateLocalToGDrive(ctx)
	if err != nil || migrated != 1 {
		t.Fatalf("MigrateLocalToGDrive migrated=%d err=%v", migrated, err)
	}
	updatedAtt, err := r.GetAttachment(ctx, att.ID)
	if err != nil || updatedAtt.StorageBackend != models.StorageBackendGDrive || updatedAtt.DriveFileID == "" {
		t.Fatalf("expected migrated gdrive attachment, got %+v err=%v", updatedAtt, err)
	}

	// Simulate folder deleted on Drive -> should recreate and retry upload cleanly
	mock.mu.Lock()
	mock.folderTrash = true
	mock.mu.Unlock()
	res2, err := router.Upload(ctx, models.ItemTypeDocument, "passport.png", "image/png", strings.NewReader("png-payload"))
	if err != nil || res2.Backend != models.StorageBackendGDrive {
		t.Fatalf("Upload with folder retry failed: res=%+v err=%v", res2, err)
	}

	// Open file back from Drive
	rc, err := router.Open(ctx, &models.Attachment{StorageBackend: models.StorageBackendGDrive, DriveFileID: res2.DriveFileID})
	if err != nil {
		t.Fatalf("Open from Drive: %v", err)
	}
	content, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Contains(content, []byte("png-payload")) {
		t.Fatalf("expected uploaded payload in Drive download, got %q", string(content))
	}

	// Trash moves to Drive trash (PATCH trashed:true)
	if err := router.Trash(ctx, &models.Attachment{StorageBackend: models.StorageBackendGDrive, DriveFileID: res2.DriveFileID}); err != nil {
		t.Fatalf("Trash on Drive: %v", err)
	}
	mock.mu.Lock()
	isTrashed := mock.trashed[res2.DriveFileID]
	mock.mu.Unlock()
	if !isTrashed {
		t.Fatalf("expected file %s to be marked trashed=true in Drive", res2.DriveFileID)
	}

	// Disconnect clears Drive settings
	if err := gd.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	if gd.IsConnected(ctx) {
		t.Fatalf("expected IsConnected=false after Disconnect")
	}
}

func TestBuildAttachmentFileName(t *testing.T) {
	fixedNow := time.Date(2026, 12, 12, 14, 30, 0, 0, time.UTC)

	tests := []struct {
		name      string
		title     string
		origName  string
		mime      string
		shortHash string
		want      string
	}{
		{
			name:      "english title with android numeric camera filename",
			title:     "Obb debit card",
			origName:  "17969094695161513892581423349552.jpg",
			mime:      "image/jpeg",
			shortHash: "a8f3d1",
			want:      "Obb-debit-card_2026-12-12_a8f3d1.jpg",
		},
		{
			name:      "cyrillic title with punctuation and uppercase ext",
			title:     "Лична карта (Иван)",
			origName:  "IMG_001.JPG",
			mime:      "image/jpeg",
			shortHash: "4c9e02",
			want:      "Лична-карта-Иван_2026-12-12_4c9e02.jpg",
		},
		{
			name:      "missing ext inferred from image/jpeg",
			title:     "Car Insurance",
			origName:  "camera-upload",
			mime:      "image/jpeg",
			shortHash: "112233",
			want:      "Car-Insurance_2026-12-12_112233.jpg",
		},
		{
			name:      "missing ext inferred from application/pdf",
			title:     "Lease Agreement",
			origName:  "scan",
			mime:      "application/pdf",
			shortHash: "abcdef",
			want:      "Lease-Agreement_2026-12-12_abcdef.pdf",
		},
		{
			name:      "empty or punctuation-only title falls back to attachment",
			title:     "--- !!! ---",
			origName:  "photo.png",
			mime:      "image/png",
			shortHash: "a8f3d1",
			want:      "attachment_2026-12-12_a8f3d1.png",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildAttachmentFileName(tc.title, tc.origName, tc.mime, fixedNow, tc.shortHash)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("long cyrillic title truncates safely on rune boundary", func(t *testing.T) {
		longTitle := strings.Repeat("Документ ", 15)
		got := BuildAttachmentFileName(longTitle, "file.webp", "image/webp", fixedNow, "deadbe")
		if !utf8.ValidString(got) {
			t.Fatalf("result is not valid UTF-8: %q", got)
		}
		parts := strings.SplitN(got, "_", 2)
		if len(parts) != 2 {
			t.Fatalf("unexpected format: %q", got)
		}
		if utf8.RuneCountInString(parts[0]) > 60 {
			t.Fatalf("slug exceeded 60 runes: %d (%q)", utf8.RuneCountInString(parts[0]), parts[0])
		}
		if strings.HasSuffix(parts[0], "-") {
			t.Fatalf("slug should not end with trailing dash: %q", parts[0])
		}
	})
}
