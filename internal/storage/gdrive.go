package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/cecobbb/homedocs/internal/crypto"
	"github.com/cecobbb/homedocs/internal/models"
	"github.com/cecobbb/homedocs/internal/repo"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

const (
	folderMimeType       = "application/vnd.google-apps.folder"
	rootFolderName       = "HomeDocs"
	docsFolderName       = "Documents"
	warrantiesFolderName = "Warranties"
)

type GDriveConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	SecretKey    []byte
	Repo         *repo.Repo
	Endpoint     *oauth2.Endpoint
	DriveBaseURL string
	RevokeURL    string
	HTTPClient   *http.Client
}

type GDriveManager struct {
	oauthCfg     *oauth2.Config
	secretKey    []byte
	repo         *repo.Repo
	driveBaseURL string
	revokeURL    string
	httpClient   *http.Client
	folderMu     sync.Mutex
}

func NewGDriveManager(cfg GDriveConfig) *GDriveManager {
	ep := google.Endpoint
	if cfg.Endpoint != nil {
		ep = *cfg.Endpoint
	}
	revokeURL := cfg.RevokeURL
	if revokeURL == "" && cfg.Endpoint == nil {
		revokeURL = "https://oauth2.googleapis.com/revoke"
	}

	driveBaseURL := cfg.DriveBaseURL
	if driveBaseURL != "" && !strings.HasSuffix(driveBaseURL, "/") {
		driveBaseURL += "/"
	}

	return &GDriveManager{
		oauthCfg: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       []string{drive.DriveFileScope},
			Endpoint:     ep,
		},
		secretKey:    cfg.SecretKey,
		repo:         cfg.Repo,
		driveBaseURL: driveBaseURL,
		revokeURL:    revokeURL,
		httpClient:   cfg.HTTPClient,
	}
}

func (g *GDriveManager) IsConfigured() bool {
	return g.oauthCfg.ClientID != "" && g.oauthCfg.ClientSecret != ""
}

func (g *GDriveManager) IsConnected(ctx context.Context) bool {
	if !g.IsConfigured() {
		return false
	}
	_, err := g.loadToken(ctx)
	return err == nil
}

func (g *GDriveManager) Status(ctx context.Context) (models.GDriveStatus, error) {
	pending, err := g.repo.CountLocalAttachments(ctx)
	if err != nil {
		return models.GDriveStatus{}, err
	}
	st := models.GDriveStatus{
		Configured:        g.IsConfigured(),
		Connected:         g.IsConnected(ctx),
		LocalPendingCount: pending,
	}
	if st.Connected {
		st.Email = g.getStringSetting(ctx, repo.SettingGDriveAccountEmail)
		st.FolderID = g.getStringSetting(ctx, repo.SettingGDriveRootFolderID)
		if st.FolderID != "" {
			st.FolderLink = "https://drive.google.com/drive/folders/" + st.FolderID
		}
	}
	return st, nil
}

func (g *GDriveManager) AuthURL(state string) (string, error) {
	if !g.IsConfigured() {
		return "", ErrDriveNotConfigured
	}
	return g.oauthCfg.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent"),
	), nil
}

func (g *GDriveManager) HandleCallback(ctx context.Context, code string) (string, error) {
	if !g.IsConfigured() {
		return "", ErrDriveNotConfigured
	}

	exCtx := ctx
	if g.httpClient != nil {
		exCtx = context.WithValue(ctx, oauth2.HTTPClient, g.httpClient)
	}
	tok, err := g.oauthCfg.Exchange(exCtx, code)
	if err != nil {
		return "", fmt.Errorf("exchange OAuth code: %w", err)
	}
	if err := g.saveToken(ctx, tok); err != nil {
		return "", fmt.Errorf("persist OAuth token: %w", err)
	}

	srv, err := g.newService(ctx)
	if err != nil {
		return "", err
	}

	if _, _, err := g.ensureFolderHierarchy(ctx, srv, true); err != nil {
		return "", fmt.Errorf("initialize Drive folders: %w", err)
	}

	var email string
	if about, err := srv.About.Get().Fields("user(emailAddress)").Do(); err == nil && about.User != nil {
		email = about.User.EmailAddress
		_ = g.setStringSetting(ctx, repo.SettingGDriveAccountEmail, email)
	}

	return email, nil
}

func (g *GDriveManager) Disconnect(ctx context.Context) error {
	if tok, err := g.loadToken(ctx); err == nil && g.revokeURL != "" {
		revokeToken := tok.RefreshToken
		if revokeToken == "" {
			revokeToken = tok.AccessToken
		}
		if revokeToken != "" {
			form := url.Values{"token": {revokeToken}}
			client := http.DefaultClient
			if g.httpClient != nil {
				client = g.httpClient
			}
			req, _ := http.NewRequestWithContext(ctx, http.MethodPost, g.revokeURL, strings.NewReader(form.Encode()))
			if req != nil {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				if resp, err := client.Do(req); err == nil {
					_ = resp.Body.Close()
				}
			}
		}
	}

	for _, key := range []string{
		repo.SettingGDriveOAuthTokenEnc,
		repo.SettingGDriveAccountEmail,
		repo.SettingGDriveRootFolderID,
		repo.SettingGDriveDocsFolderID,
		repo.SettingGDriveWarrantiesFolder,
	} {
		if err := g.repo.DeleteSetting(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

func (g *GDriveManager) Upload(ctx context.Context, itemType, fileName, mimeType string, r io.Reader) (*UploadResult, error) {
	srv, err := g.newService(ctx)
	if err != nil {
		return nil, err
	}

	// Spool stream to a temporary file so we have exact byte size and safe rewind on retry.
	tmp, err := os.CreateTemp("", "homedocs-gdrive-*")
	if err != nil {
		return nil, fmt.Errorf("create temp upload spool: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	sizeBytes, err := io.Copy(tmp, r)
	if err != nil {
		return nil, fmt.Errorf("spool upload: %w", err)
	}

	safeName := SanitizeFileName(fileName)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	for attempt := 0; attempt < 2; attempt++ {
		docsID, warrantiesID, err := g.ensureFolderHierarchy(ctx, srv, attempt > 0)
		if err != nil {
			return nil, err
		}
		parentID := docsID
		if itemType == models.ItemTypeWarranty {
			parentID = warrantiesID
		}

		if _, err := tmp.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}

		meta := &drive.File{
			Name:     safeName,
			Parents:  []string{parentID},
			MimeType: mimeType,
		}
		created, err := srv.Files.Create(meta).
			Media(tmp, googleapi.ContentType(mimeType)).
			Fields("id, webViewLink, size").
			Do()
		if err != nil {
			if attempt == 0 && isNotFoundErr(err) {
				g.clearCachedFolders(ctx)
				continue
			}
			return nil, fmt.Errorf("drive upload: %w", err)
		}

		finalSize := sizeBytes
		if created.Size > 0 {
			finalSize = created.Size
		}
		webViewLink := created.WebViewLink
		if webViewLink == "" && created.Id != "" {
			webViewLink = "https://drive.google.com/file/d/" + created.Id + "/view"
		}

		return &UploadResult{
			Backend:          models.StorageBackendGDrive,
			DriveFileID:      created.Id,
			DriveWebViewLink: webViewLink,
			SizeBytes:        finalSize,
		}, nil
	}

	return nil, errors.New("drive upload failed after folder refresh")
}

func (g *GDriveManager) Open(ctx context.Context, att *models.Attachment) (io.ReadCloser, error) {
	if att.DriveFileID == "" {
		return nil, errors.New("attachment missing drive file ID")
	}
	srv, err := g.newService(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := srv.Files.Get(att.DriveFileID).Download()
	if err != nil {
		return nil, fmt.Errorf("drive download %s: %w", att.DriveFileID, err)
	}
	return resp.Body, nil
}

func (g *GDriveManager) Trash(ctx context.Context, att *models.Attachment) error {
	if att.DriveFileID == "" {
		return nil
	}
	srv, err := g.newService(ctx)
	if err != nil {
		return err
	}
	_, err = srv.Files.Update(att.DriveFileID, &drive.File{
		Trashed:         true,
		ForceSendFields: []string{"Trashed"},
	}).
		Fields("id, trashed").
		Do()
	if err != nil {
		if isNotFoundErr(err) {
			return nil
		}
		return fmt.Errorf("drive trash %s: %w", att.DriveFileID, err)
	}
	return nil
}

func (g *GDriveManager) newService(ctx context.Context) (*drive.Service, error) {
	if !g.IsConfigured() {
		return nil, ErrDriveNotConfigured
	}
	tok, err := g.loadToken(ctx)
	if err != nil {
		return nil, ErrDriveNotConnected
	}

	tsCtx := context.Background()
	if g.httpClient != nil {
		tsCtx = context.WithValue(tsCtx, oauth2.HTTPClient, g.httpClient)
	}

	ts := &persistingTokenSource{
		base:    g.oauthCfg.TokenSource(tsCtx, tok),
		current: tok,
		saveFn: func(updated *oauth2.Token) error {
			return g.saveToken(context.Background(), updated)
		},
	}

	httpClient := oauth2.NewClient(tsCtx, ts)
	opts := []option.ClientOption{option.WithHTTPClient(httpClient)}
	if g.driveBaseURL != "" {
		opts = append(opts, option.WithEndpoint(g.driveBaseURL))
	}

	srv, err := drive.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("create drive service: %w", err)
	}
	return srv, nil
}

func (g *GDriveManager) ensureFolderHierarchy(ctx context.Context, srv *drive.Service, forceRefresh bool) (docsID string, warrantiesID string, err error) {
	g.folderMu.Lock()
	defer g.folderMu.Unlock()

	rootID := g.getStringSetting(ctx, repo.SettingGDriveRootFolderID)
	docsID = g.getStringSetting(ctx, repo.SettingGDriveDocsFolderID)
	warrantiesID = g.getStringSetting(ctx, repo.SettingGDriveWarrantiesFolder)

	if !forceRefresh && rootID != "" && docsID != "" && warrantiesID != "" {
		return docsID, warrantiesID, nil
	}

	rootID, err = g.findOrCreateFolder(srv, rootFolderName, "")
	if err != nil {
		return "", "", err
	}
	docsID, err = g.findOrCreateFolder(srv, docsFolderName, rootID)
	if err != nil {
		return "", "", err
	}
	warrantiesID, err = g.findOrCreateFolder(srv, warrantiesFolderName, rootID)
	if err != nil {
		return "", "", err
	}

	_ = g.setStringSetting(ctx, repo.SettingGDriveRootFolderID, rootID)
	_ = g.setStringSetting(ctx, repo.SettingGDriveDocsFolderID, docsID)
	_ = g.setStringSetting(ctx, repo.SettingGDriveWarrantiesFolder, warrantiesID)
	return docsID, warrantiesID, nil
}

func (g *GDriveManager) findOrCreateFolder(srv *drive.Service, name, parentID string) (string, error) {
	q := fmt.Sprintf("name = '%s' and mimeType = '%s' and trashed = false", escapeDriveQuery(name), folderMimeType)
	if parentID != "" {
		q += fmt.Sprintf(" and '%s' in parents", escapeDriveQuery(parentID))
	} else {
		q += " and 'root' in parents"
	}

	list, err := srv.Files.List().Q(q).Fields("files(id, name)").PageSize(1).Do()
	if err == nil && len(list.Files) > 0 && list.Files[0].Id != "" {
		return list.Files[0].Id, nil
	}

	folder := &drive.File{
		Name:     name,
		MimeType: folderMimeType,
	}
	if parentID != "" {
		folder.Parents = []string{parentID}
	}

	created, err := srv.Files.Create(folder).Fields("id").Do()
	if err != nil {
		return "", fmt.Errorf("create drive folder %q: %w", name, err)
	}
	return created.Id, nil
}

func (g *GDriveManager) clearCachedFolders(ctx context.Context) {
	_ = g.repo.DeleteSetting(ctx, repo.SettingGDriveRootFolderID)
	_ = g.repo.DeleteSetting(ctx, repo.SettingGDriveDocsFolderID)
	_ = g.repo.DeleteSetting(ctx, repo.SettingGDriveWarrantiesFolder)
}

func (g *GDriveManager) saveToken(ctx context.Context, tok *oauth2.Token) error {
	raw, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	enc, err := crypto.Encrypt(g.secretKey, raw)
	if err != nil {
		return err
	}
	return g.setStringSetting(ctx, repo.SettingGDriveOAuthTokenEnc, enc)
}

func (g *GDriveManager) loadToken(ctx context.Context) (*oauth2.Token, error) {
	enc := g.getStringSetting(ctx, repo.SettingGDriveOAuthTokenEnc)
	if enc == "" {
		return nil, ErrDriveNotConnected
	}
	raw, err := crypto.Decrypt(g.secretKey, enc)
	if err != nil {
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal(raw, &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func (g *GDriveManager) getStringSetting(ctx context.Context, key string) string {
	raw, err := g.repo.GetSetting(ctx, key)
	if err != nil {
		return ""
	}
	var val string
	if json.Unmarshal([]byte(raw), &val) != nil {
		return ""
	}
	return val
}

func (g *GDriveManager) setStringSetting(ctx context.Context, key, val string) error {
	b, _ := json.Marshal(val)
	return g.repo.SetSetting(ctx, key, string(b))
}

type persistingTokenSource struct {
	mu      sync.Mutex
	base    oauth2.TokenSource
	current *oauth2.Token
	saveFn  func(*oauth2.Token) error
}

func (p *persistingTokenSource) Token() (*oauth2.Token, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	tok, err := p.base.Token()
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken == "" && p.current != nil {
		tok.RefreshToken = p.current.RefreshToken
	}

	if p.current == nil || tok.AccessToken != p.current.AccessToken || tok.RefreshToken != p.current.RefreshToken {
		cp := *tok
		p.current = &cp
		_ = p.saveFn(&cp)
	}
	return tok, nil
}

func isNotFoundErr(err error) bool {
	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		return apiErr.Code == http.StatusNotFound
	}
	return false
}

func escapeDriveQuery(s string) string {
	return strings.ReplaceAll(s, `'`, `\'`)
}
