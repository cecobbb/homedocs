package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxScanUploadBytes = 15 << 20 // 15 MB
	defaultGeminiModel = "gemini-3.8-flash"
	defaultGeminiURL   = "https://generativelanguage.googleapis.com"
)

var allowedScanMimeTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
	"image/gif":       true,
	"image/heic":      true,
	"image/avif":      true,
	"application/pdf": true,
}

type aiScanExtracted struct {
	SuggestedType  string `json:"suggestedType"`
	Title          string `json:"title,omitempty"`
	CategoryName   string `json:"categoryName,omitempty"`
	ExpiresAt      string `json:"expiresAt,omitempty"`
	IssuedAt       string `json:"issuedAt,omitempty"`
	Issuer         string `json:"issuer,omitempty"`
	DocNumber      string `json:"docNumber,omitempty"`
	RenewalURL     string `json:"renewalUrl,omitempty"`
	PurchasedAt    string `json:"purchasedAt,omitempty"`
	WarrantyMonths int    `json:"warrantyMonths,omitempty"`
	Brand          string `json:"brand,omitempty"`
	SerialNumber   string `json:"serialNumber,omitempty"`
	Vendor         string `json:"vendor,omitempty"`
	Price          string `json:"price,omitempty"`
	Currency       string `json:"currency,omitempty"`
	Summary        string `json:"summary,omitempty"`
}

type aiScanResponse struct {
	SuggestedType  string `json:"suggestedType"`
	Title          string `json:"title,omitempty"`
	CategoryName   string `json:"categoryName,omitempty"`
	ExpiresAt      string `json:"expiresAt,omitempty"`
	IssuedAt       string `json:"issuedAt,omitempty"`
	Issuer         string `json:"issuer,omitempty"`
	DocNumber      string `json:"docNumber,omitempty"`
	RenewalURL     string `json:"renewalUrl,omitempty"`
	PurchasedAt    string `json:"purchasedAt,omitempty"`
	WarrantyMonths int    `json:"warrantyMonths,omitempty"`
	Brand          string `json:"brand,omitempty"`
	SerialNumber   string `json:"serialNumber,omitempty"`
	Vendor         string `json:"vendor,omitempty"`
	Price          string `json:"price,omitempty"`
	Currency       string `json:"currency,omitempty"`
	RawText        string `json:"rawText,omitempty"`
	Engine         string `json:"engine"`
	Model          string `json:"model"`
}

func (s *Server) handleScanStatus(w http.ResponseWriter, _ *http.Request) {
	model := s.cfg.GeminiModel
	if model == "" {
		model = defaultGeminiModel
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"aiConfigured": strings.TrimSpace(s.cfg.GeminiAPIKey) != "",
		"model":        model,
	})
}

func (s *Server) handleAIScan(w http.ResponseWriter, r *http.Request) {
	apiKey := strings.TrimSpace(s.cfg.GeminiAPIKey)
	if apiKey == "" {
		writeError(w, http.StatusServiceUnavailable, "AI scan is not configured on this server")
		return
	}

	user := userFromContext(r.Context())
	rateKey := "scan:" + clientIP(r)
	if user != nil && user.ID != "" {
		rateKey = "scan:" + user.ID
	}
	if !s.limiter.allow(rateKey) {
		writeError(w, http.StatusTooManyRequests, "too many scan requests, please wait a moment")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxScanUploadBytes+(1<<20))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "scan file exceeds max limit (15 MB)")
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

	if header.Size > maxScanUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "scan file exceeds max limit (15 MB)")
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if blockedExtensions[ext] {
		writeError(w, http.StatusBadRequest, "unsupported or unsafe file type")
		return
	}

	rawBytes, err := io.ReadAll(io.LimitReader(file, maxScanUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read scan file")
		return
	}
	if len(rawBytes) == 0 {
		writeError(w, http.StatusBadRequest, "scan file is empty")
		return
	}
	if len(rawBytes) > maxScanUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "scan file exceeds max limit (15 MB)")
		return
	}

	sniffLen := min(len(rawBytes), 512)
	detectedMime := resolveSafeMimeType(rawBytes[:sniffLen], ext, header.Header.Get("Content-Type"))
	if !allowedScanMimeTypes[detectedMime] {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("AI scan supports images and PDFs only (got %q)", detectedMime))
		return
	}

	catNames := make([]string, 0)
	if cats, err := s.repo.ListCategories(r.Context()); err == nil {
		for _, c := range cats {
			if name := strings.TrimSpace(c.Name); name != "" {
				catNames = append(catNames, name)
			}
		}
	}

	model := s.cfg.GeminiModel
	if model == "" {
		model = defaultGeminiModel
	}
	baseURL := strings.TrimRight(s.cfg.GeminiBaseURL, "/")
	if baseURL == "" {
		baseURL = defaultGeminiURL
	}

	b64Data := base64.StdEncoding.EncodeToString(rawBytes)
	var mediaBlock map[string]any
	if detectedMime == "application/pdf" {
		mediaBlock = map[string]any{
			"type":      "document",
			"data":      b64Data,
			"mime_type": detectedMime,
		}
	} else {
		mediaBlock = map[string]any{
			"type":       "image",
			"data":       b64Data,
			"mime_type":  detectedMime,
			"resolution": "high",
		}
	}

	promptText := fmt.Sprintf(
		"Extract document or warranty fields from this file. Today's date is %s. Existing categories: %s.",
		time.Now().UTC().Format("2006-01-02"),
		strings.Join(catNames, ", "),
	)

	reqPayload := map[string]any{
		"model": model,
		"store": false,
		"system_instruction": "You extract structured household document and product warranty fields from images or PDFs (including English and Bulgarian IDs, passports, bank cards, insurance policies, contracts, invoices, and store receipts). Normalize all dates strictly to YYYY-MM-DD. For warranties/receipts that specify purchase date and warranty duration without an explicit expiry date, compute expiresAt. Suggest the closest matching categoryName from the provided existing categories list when applicable. Leave unknown fields empty or omit them; never fabricate values. Put a concise plain-text transcription of key details in summary.",
		"input": []any{
			map[string]any{"type": "text", "text": promptText},
			mediaBlock,
		},
		"response_format": map[string]any{
			"type":      "text",
			"mime_type": "application/json",
			"schema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"suggestedType":  map[string]any{"type": "string", "enum": []string{"document", "warranty"}},
					"title":          map[string]any{"type": "string"},
					"categoryName":   map[string]any{"type": "string"},
					"expiresAt":      map[string]any{"type": "string"},
					"issuedAt":       map[string]any{"type": "string"},
					"issuer":         map[string]any{"type": "string"},
					"docNumber":      map[string]any{"type": "string"},
					"renewalUrl":     map[string]any{"type": "string"},
					"purchasedAt":    map[string]any{"type": "string"},
					"warrantyMonths": map[string]any{"type": "integer"},
					"brand":          map[string]any{"type": "string"},
					"serialNumber":   map[string]any{"type": "string"},
					"vendor":         map[string]any{"type": "string"},
					"price":          map[string]any{"type": "string"},
					"currency":       map[string]any{"type": "string"},
					"summary":        map[string]any{"type": "string"},
				},
				"required": []string{"suggestedType"},
			},
		},
	}

	reqBody, err := json.Marshal(reqPayload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encode AI scan request")
		return
	}

	upCtx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()

	upReq, err := http.NewRequestWithContext(upCtx, http.MethodPost, baseURL+"/v1beta/interactions", bytes.NewReader(reqBody))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to build AI scan request")
		return
	}
	upReq.Header.Set("x-goog-api-key", apiKey)
	upReq.Header.Set("Content-Type", "application/json")
	upReq.Header.Set("Api-Revision", "2026-05-20")

	client := &http.Client{Timeout: 50 * time.Second}
	upResp, err := client.Do(upReq)
	if err != nil {
		s.logger.Error("gemini AI scan request failed", "err", err)
		writeError(w, http.StatusBadGateway, "AI scan provider request failed")
		return
	}
	defer func() { _ = upResp.Body.Close() }()

	respBytes, err := io.ReadAll(io.LimitReader(upResp.Body, 4<<20))
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to read AI scan response")
		return
	}

	if upResp.StatusCode == http.StatusTooManyRequests {
		writeError(w, http.StatusTooManyRequests, "Gemini API rate limit reached — wait a moment or switch to Local OCR")
		return
	}
	if upResp.StatusCode == http.StatusUnauthorized || upResp.StatusCode == http.StatusForbidden {
		writeError(w, http.StatusBadGateway, "Gemini API key is invalid or unauthorized")
		return
	}
	if upResp.StatusCode < 200 || upResp.StatusCode >= 300 {
		snippet := string(respBytes)
		if len(snippet) > 400 {
			snippet = snippet[:400]
		}
		s.logger.Error("gemini AI scan upstream error", "status", upResp.StatusCode, "body", snippet)
		writeError(w, http.StatusBadGateway, "AI scan provider returned an error")
		return
	}

	rawJSONText, err := extractInteractionsJSONText(respBytes)
	if err != nil {
		s.logger.Error("gemini AI scan parse response", "err", err)
		writeError(w, http.StatusBadGateway, "AI scan returned an unreadable response")
		return
	}

	var parsed aiScanExtracted
	if err := json.Unmarshal([]byte(stripMarkdownJSONFence(rawJSONText)), &parsed); err != nil {
		s.logger.Error("gemini AI scan unmarshal json", "err", err, "raw", rawJSONText)
		writeError(w, http.StatusBadGateway, "AI scan returned malformed JSON output")
		return
	}

	out := sanitizeAIScanResponse(parsed, model)
	writeJSON(w, http.StatusOK, out)
}

func extractInteractionsJSONText(respBytes []byte) (string, error) {
	var envelope struct {
		OutputText string `json:"output_text"`
		Outputs    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"outputs"`
		Steps []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(respBytes, &envelope); err != nil {
		return "", err
	}

	for i := len(envelope.Steps) - 1; i >= 0; i-- {
		step := envelope.Steps[i]
		if step.Type == "model_output" {
			var parts []string
			for _, c := range step.Content {
				if c.Type == "text" && strings.TrimSpace(c.Text) != "" {
					parts = append(parts, c.Text)
				}
			}
			if len(parts) > 0 {
				return strings.Join(parts, "\n"), nil
			}
		}
	}

	for i := len(envelope.Outputs) - 1; i >= 0; i-- {
		if envelope.Outputs[i].Type == "text" && strings.TrimSpace(envelope.Outputs[i].Text) != "" {
			return envelope.Outputs[i].Text, nil
		}
	}

	if strings.TrimSpace(envelope.OutputText) != "" {
		return envelope.OutputText, nil
	}
	return "", fmt.Errorf("no text output found in interactions response")
}

func stripMarkdownJSONFence(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}
	lines := strings.Split(trimmed, "\n")
	if len(lines) >= 2 && strings.HasPrefix(strings.TrimSpace(lines[0]), "```") {
		lines = lines[1:]
	}
	if len(lines) >= 1 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
		lines = lines[:len(lines)-1]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func sanitizeScanDate(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return ""
	}
	return trimmed
}

func sanitizeAIScanResponse(in aiScanExtracted, model string) aiScanResponse {
	suggestedType := strings.ToLower(strings.TrimSpace(in.SuggestedType))
	if suggestedType != "document" && suggestedType != "warranty" {
		suggestedType = "document"
	}

	warrantyMonths := in.WarrantyMonths
	if warrantyMonths <= 0 || warrantyMonths > 600 {
		warrantyMonths = 0
	}

	return aiScanResponse{
		SuggestedType:  suggestedType,
		Title:          strings.TrimSpace(in.Title),
		CategoryName:   strings.TrimSpace(in.CategoryName),
		ExpiresAt:      sanitizeScanDate(in.ExpiresAt),
		IssuedAt:       sanitizeScanDate(in.IssuedAt),
		Issuer:         strings.TrimSpace(in.Issuer),
		DocNumber:      strings.TrimSpace(in.DocNumber),
		RenewalURL:     strings.TrimSpace(in.RenewalURL),
		PurchasedAt:    sanitizeScanDate(in.PurchasedAt),
		WarrantyMonths: warrantyMonths,
		Brand:          strings.TrimSpace(in.Brand),
		SerialNumber:   strings.TrimSpace(in.SerialNumber),
		Vendor:         strings.TrimSpace(in.Vendor),
		Price:          strings.TrimSpace(in.Price),
		Currency:       strings.ToUpper(strings.TrimSpace(in.Currency)),
		RawText:        strings.TrimSpace(in.Summary),
		Engine:         "gemini",
		Model:          model,
	}
}
