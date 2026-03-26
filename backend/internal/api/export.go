package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/course-archive-explorer/backend/internal/export"
	"github.com/course-archive-explorer/backend/internal/models"
	"github.com/course-archive-explorer/backend/internal/olx"
)

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFromCtx(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil {
		http.Error(w, `{"error":"bad id"}`, http.StatusBadRequest)
		return
	}
	var rec models.CourseRecord
	if err := s.DB.First(&rec, "id = ? AND user_id = ?", id, uid).Error; err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	var body export.Request
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"json"}`, http.StatusBadRequest)
		return
	}
	var tree olx.Course
	if err := json.Unmarshal(rec.ParsedTree, &tree); err != nil {
		parsed, err := olx.ParseCourse(rec.StoragePath)
		if err != nil {
			http.Error(w, `{"error":"parse"}`, http.StatusInternalServerError)
			return
		}
		tree = *parsed
	}
	data, filename, err := export.BuildZIP(rec.StoragePath, &tree, body)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write(data)
}
