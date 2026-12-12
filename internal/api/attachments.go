package api

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/cecobbb/homedocs/internal/repo"
	"github.com/cecobbb/homedocs/internal/storage"
)

var allowedMimeTypes = map[string]bool{
	"application/pdf":    true,
	"image/jpeg":         true,
	"image/png":          true,
	"image/webp":         true,
	"image/gif":          true,
	"image/heic":         true,
	"image/avif":         true,
	"text/plain":         true,
	"text/csv":           true,
	"application/rtf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
	"application/vnd.oasis.opendocument.text":                           true,
	"application/vnd.oasis.opendocument.spreadsheet":                    true,
}

var blockedExtensions = map[string]bool{
	".html": true,
	".htm":  true,
	".svg":  true,
	".js":   true,
	".mjs":  true,
	".exe":  true,
	".bat":  true,
	".cmd":  true,
	".sh":   true,
	".msi":  true,
	".dll":  true,
}

func (s *Server) handleUploadAttachment(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	item, err := s.repo.GetItem(r.Context(), itemID)
	if err != nil {
		mapRepoErr(w, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxUploadBytes+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("upload exceeds max limit (%d MB)", s.cfg.MaxUploadBytes/(1024*1024)))
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing multipart 'file' field")
		return
	}
	defer func() { _ = file.Close() }()

	if header.Size > s.cfg.MaxUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("file exceeds maximum allowed size (%d MB)", s.cfg.MaxUploadBytes/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if blockedExtensions[ext] {
		writeError(w, http.StatusBadRequest, "unsupported or unsafe file type")
		return
	}

	sniff := make([]byte, 512)
	n, err := io.ReadFull(file, sniff)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		writeError(w, http.StatusBadRequest, "failed to read uploaded file")
		return
	}
	if n == 0 {
		writeError(w, http.StatusBadRequest, "uploaded file is empty")
		return
	}

	detectedMime := resolveSafeMimeType(sniff[:n], ext, header.Header.Get("Content-Type"))
	if !allowedMimeTypes[detectedMime] {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("file type %q is not supported", detectedMime))
		return
	}

	storedName := storage.BuildAttachmentFileName(
		item.Title,
		header.Filename,
		detectedMime,
		time.Now().UTC(),
		storage.ShortRandomHash(),
	)

	fullStream := io.MultiReader(bytes.NewReader(sniff[:n]), file)
	upRes, err := s.storage.Upload(r.Context(), item.Type, storedName, detectedMime, fullStream)
	if err != nil {
		s.logger.Error("upload attachment failed", "item_id", itemID, "err", err)
		writeError(w, http.StatusBadGateway, "failed to store attachment: "+err.Error())
		return
	}

	att, err := s.repo.CreateAttachment(r.Context(), repo.AttachmentInput{
		ItemID:           item.ID,
		FileName:         storedName,
		MimeType:         detectedMime,
		SizeBytes:        upRes.SizeBytes,
		StorageBackend:   upRes.Backend,
		DriveFileID:      upRes.DriveFileID,
		DriveWebViewLink: upRes.DriveWebViewLink,
		LocalPath:        upRes.LocalPath,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save attachment metadata")
		return
	}

	writeJSON(w, http.StatusCreated, att)
}

func (s *Server) handleDownloadAttachment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	att, err := s.repo.GetAttachment(r.Context(), id)
	if err != nil {
		mapRepoErr(w, err)
		return
	}

	rc, err := s.storage.Open(r.Context(), att)
	if err != nil {
		s.logger.Error("open attachment failed", "attachment_id", id, "backend", att.StorageBackend, "err", err)
		writeError(w, http.StatusBadGateway, "failed to load attachment content")
		return
	}
	defer func() { _ = rc.Close() }()

	disp := "inline"
	if r.URL.Query().Get("download") == "1" {
		disp = "attachment"
	}

	w.Header().Set("Content-Type", att.MimeType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disp, map[string]string{"filename": att.FileName}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	w.Header().Set("Cache-Control", "private, max-age=300")

	if _, err := io.Copy(w, rc); err != nil {
		s.logger.Warn("stream attachment interrupted", "attachment_id", id, "err", err)
	}
}

func (s *Server) handleDeleteAttachment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	att, err := s.repo.GetAttachment(r.Context(), id)
	if err != nil {
		mapRepoErr(w, err)
		return
	}

	if err := s.storage.Trash(r.Context(), att); err != nil {
		s.logger.Error("trash attachment failed", "attachment_id", id, "backend", att.StorageBackend, "err", err)
		writeError(w, http.StatusBadGateway, "failed to trash attachment file")
		return
	}

	if err := s.repo.DeleteAttachment(r.Context(), id); err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func resolveSafeMimeType(head []byte, ext, clientHeader string) string {
	sniffed := http.DetectContentType(head)
	if i := strings.Index(sniffed, ";"); i >= 0 {
		sniffed = strings.TrimSpace(sniffed[:i])
	}

	if sniffed == "application/pdf" || strings.HasPrefix(sniffed, "image/") {
		return sniffed
	}

	if ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			if i := strings.Index(byExt, ";"); i >= 0 {
				byExt = strings.TrimSpace(byExt[:i])
			}
			if allowedMimeTypes[byExt] {
				return byExt
			}
		}
	}

	if ext == ".heic" {
		return "image/heic"
	}
	if ext == ".avif" {
		return "image/avif"
	}
	if ext == ".webp" {
		return "image/webp"
	}

	if sniffed == "text/plain" && ext == ".csv" {
		return "text/csv"
	}
	if allowedMimeTypes[sniffed] {
		return sniffed
	}

	if i := strings.Index(clientHeader, ";"); i >= 0 {
		clientHeader = strings.TrimSpace(clientHeader[:i])
	}
	if allowedMimeTypes[clientHeader] && sniffed == "application/octet-stream" {
		return clientHeader
	}
	return sniffed
}
