package api

import (
	"net/http"
	"strings"

	"github.com/cecobbb/homedocs/internal/models"
)

func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.repo.ListCategories(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list categories")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ItemType string `json:"itemType"`
		Color    string `json:"color"`
		Icon     string `json:"icon"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "category name is required")
		return
	}
	if req.ItemType == "" {
		req.ItemType = "both"
	}
	if req.ItemType != models.ItemTypeDocument && req.ItemType != models.ItemTypeWarranty && req.ItemType != "both" {
		writeError(w, http.StatusBadRequest, "itemType must be 'document', 'warranty', or 'both'")
		return
	}

	cat, err := s.repo.CreateCategory(r.Context(), req.Name, req.ItemType, req.Color, req.Icon)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, cat)
}

func (s *Server) handleUpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Name     string `json:"name"`
		ItemType string `json:"itemType"`
		Color    string `json:"color"`
		Icon     string `json:"icon"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "category name is required")
		return
	}
	if req.ItemType != models.ItemTypeDocument && req.ItemType != models.ItemTypeWarranty && req.ItemType != "both" {
		writeError(w, http.StatusBadRequest, "itemType must be 'document', 'warranty', or 'both'")
		return
	}

	cat, err := s.repo.UpdateCategory(r.Context(), id, req.Name, req.ItemType, req.Color, req.Icon)
	if err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.repo.DeleteCategory(r.Context(), id); err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleListTags(w http.ResponseWriter, r *http.Request) {
	tags, err := s.repo.ListTags(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tags")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": tags})
}

func (s *Server) handleCreateTag(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "tag name is required")
		return
	}
	tag, err := s.repo.CreateTag(r.Context(), req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tag)
}

func (s *Server) handleDeleteTag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.repo.DeleteTag(r.Context(), id); err != nil {
		mapRepoErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
