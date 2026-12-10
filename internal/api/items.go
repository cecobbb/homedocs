package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cecobbb/homedocs/internal/models"
	"github.com/cecobbb/homedocs/internal/repo"
)

type itemPayload struct {
	Type               string  `json:"type"`
	Title              string  `json:"title"`
	CategoryID         *string `json:"categoryId"`
	ExpiresAt          *string `json:"expiresAt"`
	WarningDays        []int   `json:"warningDays"`
	Notes              string  `json:"notes"`
	Issuer             string  `json:"issuer"`
	DocNumber          string  `json:"docNumber"`
	IssuedAt           *string `json:"issuedAt"`
	RenewalURL         string  `json:"renewalUrl"`
	Brand              string  `json:"brand"`
	SerialNumber       string  `json:"serialNumber"`
	Vendor             string  `json:"vendor"`
	PurchasedAt        *string `json:"purchasedAt"`
	WarrantyMonths     *int    `json:"warrantyMonths"`
	PurchasePriceCents *int64  `json:"purchasePriceCents"`
	Currency           string  `json:"currency"`
	Tags               []string `json:"tags"`
}

func (p *itemPayload) toInput() (repo.ItemInput, error) {
	p.Type = strings.TrimSpace(p.Type)
	if p.Type != models.ItemTypeDocument && p.Type != models.ItemTypeWarranty {
		return repo.ItemInput{}, fmt.Errorf("type must be 'document' or 'warranty'")
	}
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" || len(p.Title) > 200 {
		return repo.ItemInput{}, fmt.Errorf("title is required (max 200 characters)")
	}

	if err := validateOptionalDate(p.ExpiresAt, "expiresAt"); err != nil {
		return repo.ItemInput{}, err
	}
	if err := validateOptionalDate(p.IssuedAt, "issuedAt"); err != nil {
		return repo.ItemInput{}, err
	}
	if err := validateOptionalDate(p.PurchasedAt, "purchasedAt"); err != nil {
		return repo.ItemInput{}, err
	}

	if p.WarrantyMonths != nil && *p.WarrantyMonths < 0 {
		return repo.ItemInput{}, fmt.Errorf("warrantyMonths must be >= 0")
	}
	if p.PurchasePriceCents != nil && *p.PurchasePriceCents < 0 {
		return repo.ItemInput{}, fmt.Errorf("purchasePriceCents must be >= 0")
	}

	return repo.ItemInput{
		Type:               p.Type,
		Title:              p.Title,
		CategoryID:         p.CategoryID,
		ExpiresAt:          p.ExpiresAt,
		WarningDays:        models.NormalizeWarningDays(p.WarningDays),
		Notes:              p.Notes,
		Issuer:             p.Issuer,
		DocNumber:          p.DocNumber,
		IssuedAt:           p.IssuedAt,
		RenewalURL:         p.RenewalURL,
		Brand:              p.Brand,
		SerialNumber:       p.SerialNumber,
		Vendor:             p.Vendor,
		PurchasedAt:        p.PurchasedAt,
		WarrantyMonths:     p.WarrantyMonths,
		PurchasePriceCents: p.PurchasePriceCents,
		Currency:           strings.ToUpper(strings.TrimSpace(p.Currency)),
		Tags:               p.Tags,
	}, nil
}

func validateOptionalDate(val *string, field string) error {
	if val == nil || strings.TrimSpace(*val) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*val)
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return fmt.Errorf("%s must be a valid YYYY-MM-DD date", field)
	}
	*val = trimmed
	return nil
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	gdStatus, err := s.gdrive.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load storage status")
		return
	}
	dash, err := s.repo.GetDashboard(r.Context(), gdStatus)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load dashboard")
		return
	}
	writeJSON(w, http.StatusOK, dash)
}

func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := repo.ItemFilter{
		Type:       strings.TrimSpace(q.Get("type")),
		Status:     strings.TrimSpace(q.Get("status")),
		CategoryID: strings.TrimSpace(q.Get("category_id")),
		Tag:        strings.TrimSpace(q.Get("tag")),
		Query:      strings.TrimSpace(q.Get("q")),
		Sort:       strings.TrimSpace(q.Get("sort")),
	}
	items, err := s.repo.ListItems(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list items")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var req itemPayload
	if !decodeJSON(w, r, &req) {
		return
	}
	in, err := req.toInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.Currency == "" {
		if appCfg, err := s.repo.GetAppSettings(r.Context()); err == nil && appCfg.DefaultCurrency != "" {
			in.Currency = appCfg.DefaultCurrency
		}
	}

	item, err := s.repo.CreateItem(r.Context(), in)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleGetItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.repo.GetItem(r.Context(), id)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleUpdateItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req itemPayload
	if !decodeJSON(w, r, &req) {
		return
	}
	in, err := req.toInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := s.repo.UpdateItem(r.Context(), id, in)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	atts, err := s.repo.DeleteItem(r.Context(), id)
	if err != nil {
		mapRepoErr(w, err)
		return
	}

	for i := range atts {
		if err := s.storage.Trash(r.Context(), &atts[i]); err != nil {
			s.logger.Warn("failed to trash attachment during item deletion",
				"item_id", id,
				"attachment_id", atts[i].ID,
				"backend", atts[i].StorageBackend,
				"err", err,
			)
		}
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleArchiveItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing, err := s.repo.GetItem(r.Context(), id)
	if err != nil {
		mapRepoErr(w, err)
		return
	}

	var req struct {
		Archived *bool `json:"archived"`
	}
	if r.ContentLength > 0 {
		if !decodeJSON(w, r, &req) {
			return
		}
	}

	targetStatus := models.ItemStatusArchived
	if req.Archived != nil {
		if !*req.Archived {
			targetStatus = models.ItemStatusActive
		}
	} else if existing.Status == models.ItemStatusArchived {
		targetStatus = models.ItemStatusActive
	}

	updated, err := s.repo.SetItemStatus(r.Context(), id, targetStatus)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleRenewItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req itemPayload
	if !decodeJSON(w, r, &req) {
		return
	}
	in, err := req.toInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	newItem, err := s.repo.RenewItem(r.Context(), id, in)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newItem)
}
