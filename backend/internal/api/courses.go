package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/course-archive-explorer/backend/internal/models"
	"github.com/course-archive-explorer/backend/internal/olx"
	"github.com/course-archive-explorer/backend/internal/storage"
)

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFromCtx(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if err := r.ParseMultipartForm(512 << 20); err != nil {
		http.Error(w, `{"error":"multipart"}`, http.StatusBadRequest)
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"file required"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	tmpZip := filepath.Join(s.DataDir, "tmp", fmt.Sprintf("upload-%d-%s", uid, sanitizeFileName(hdr.Filename)))
	_ = os.MkdirAll(filepath.Dir(tmpZip), 0755)
	out, err := os.Create(tmpZip)
	if err != nil {
		http.Error(w, `{"error":"storage"}`, http.StatusInternalServerError)
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		http.Error(w, `{"error":"write"}`, http.StatusInternalServerError)
		return
	}
	out.Close()

	tmpZip, err = storage.NormalizeArchivePath(tmpZip)
	if err != nil {
		_ = os.Remove(tmpZip)
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	dest := filepath.Join(s.DataDir, "courses", fmt.Sprintf("u%d", uid), fmt.Sprintf("c%d", time.Now().UnixNano()))
	_ = os.MkdirAll(dest, 0755)
	if err := storage.ExtractArchive(tmpZip, dest); err != nil {
		_ = os.Remove(tmpZip)
		http.Error(w, `{"error":"extract: `+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	_ = os.Remove(tmpZip)

	olxRoot, err := olx.FindOLXRoot(dest)
	if err != nil {
		_ = storage.RemoveAll(dest)
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	parsed, err := olx.ParseCourse(olxRoot)
	if err != nil {
		_ = storage.RemoveAll(dest)
		http.Error(w, `{"error":"parse: `+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	treeJSON, err := olx.CourseToJSON(parsed)
	if err != nil {
		_ = storage.RemoveAll(dest)
		http.Error(w, `{"error":"json"}`, http.StatusInternalServerError)
		return
	}

	rec := models.CourseRecord{
		UserID:      uid,
		DisplayName: parsed.DisplayName,
		Org:         parsed.Org,
		CourseID:    parsed.CourseID,
		StoragePath: olxRoot,
		ParsedTree:  treeJSON,
	}
	if err := s.DB.Create(&rec).Error; err != nil {
		_ = storage.RemoveAll(dest)
		http.Error(w, `{"error":"db"}`, http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{
		"id":           rec.ID,
		"display_name": rec.DisplayName,
		"org":          rec.Org,
		"course_id":    rec.CourseID,
		"stats":        parsed.Stats,
	})
}

func (s *Server) handleListCourses(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFromCtx(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var list []models.CourseRecord
	if err := s.DB.Where("user_id = ?", uid).Order("id desc").Find(&list).Error; err != nil {
		http.Error(w, `{"error":"db"}`, http.StatusInternalServerError)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, c := range list {
		var tree olx.Course
		_ = json.Unmarshal(c.ParsedTree, &tree)
		out = append(out, map[string]any{
			"id":           c.ID,
			"display_name": c.DisplayName,
			"org":          c.Org,
			"course_id":    c.CourseID,
			"created_at":   c.CreatedAt,
			"stats":        tree.Stats,
		})
	}
	writeJSON(w, map[string]any{"courses": out})
}

func (s *Server) handleGetCourse(w http.ResponseWriter, r *http.Request) {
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
	var tree olx.Course
	if err := json.Unmarshal(rec.ParsedTree, &tree); err != nil {
		parsed, err := olx.ParseCourse(rec.StoragePath)
		if err != nil {
			http.Error(w, `{"error":"parse"}`, http.StatusInternalServerError)
			return
		}
		tree = *parsed
	}
	writeJSON(w, map[string]any{
		"id":           rec.ID,
		"display_name": rec.DisplayName,
		"org":          rec.Org,
		"course_id":    rec.CourseID,
		"course":       tree,
	})
}

func (s *Server) handleDeleteCourse(w http.ResponseWriter, r *http.Request) {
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
	_ = storage.RemoveAll(rec.StoragePath)
	s.DB.Delete(&rec)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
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
	componentID := chi.URLParam(r, "componentId")

	var rec models.CourseRecord
	if err := s.DB.First(&rec, "id = ? AND user_id = ?", id, uid).Error; err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	var tree olx.Course
	if err := json.Unmarshal(rec.ParsedTree, &tree); err != nil {
		http.Error(w, `{"error":"parse"}`, http.StatusInternalServerError)
		return
	}

	// Find component in flat list.
	var comp *olx.Component
	for i := range tree.Flat {
		if tree.Flat[i].ID == componentID {
			comp = &tree.Flat[i]
			break
		}
	}
	if comp == nil {
		// Fallback: walk chapters.
		outer:
		for _, ch := range tree.Chapters {
			for _, sq := range ch.Sequentials {
				for _, v := range sq.Verticals {
					for i := range v.Components {
						if v.Components[i].ID == componentID {
							comp = &v.Components[i]
							break outer
						}
					}
				}
			}
		}
	}
	if comp == nil {
		http.Error(w, `{"error":"component not found"}`, http.StatusNotFound)
		return
	}

	type previewResp struct {
		Type       string `json:"type"`
		Label      string `json:"label,omitempty"`
		Content    string `json:"content,omitempty"`
		VideoURL   string `json:"video_url,omitempty"`
		EdxVideoID string `json:"edx_video_id,omitempty"`
	}

	resp := previewResp{Type: comp.Type, Label: comp.Label}
	if resp.Label == "" {
		resp.Label = comp.DisplayName
	}

	switch comp.Type {
	case "html":
		if comp.HTMLRel != "" {
			data, err := os.ReadFile(filepath.Join(rec.StoragePath, comp.HTMLRel))
			if err == nil {
				resp.Content = string(data)
			} else {
				resp.Content = "Could not read HTML file."
			}
		} else {
			resp.Content = "No HTML file associated."
		}
	case "problem":
		if comp.ProblemRel != "" {
			data, err := os.ReadFile(filepath.Join(rec.StoragePath, comp.ProblemRel))
			if err == nil {
				resp.Content = string(data)
			} else {
				resp.Content = "Could not read problem file."
			}
		} else {
			resp.Content = "No problem file associated."
		}
	case "video":
		resp.VideoURL = comp.VideoURL
		resp.EdxVideoID = comp.EdxVideoID
	default:
		resp.Content = "No preview available for type: " + comp.Type
	}

	writeJSON(w, resp)
}

func sanitizeFileName(s string) string {
	b := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '/' || r == '\\' {
			continue
		}
		b = append(b, r)
	}
	if len(b) > 80 {
		b = b[:80]
	}
	return string(b)
}
