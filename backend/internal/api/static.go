package api

import (
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/course-archive-explorer/backend/internal/models"
)

var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true,
	".gif": true, ".webp": true, ".svg": true,
}

var textExts = map[string]bool{
	".html": true, ".htm": true, ".css": true,
	".txt": true, ".xml": true, ".json": true,
	".srt": true, ".js": true, ".ts": true, ".md": true,
}

type staticFileInfo struct {
	Path    string `json:"path"`    // relative to StoragePath, e.g. "static/foo.png"
	Name    string `json:"name"`    // basename
	Size    int64  `json:"size"`
	IsImage bool   `json:"is_image"`
	IsText  bool   `json:"is_text"`
}

func (s *Server) handleStaticList(w http.ResponseWriter, r *http.Request) {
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

	staticDir := filepath.Join(rec.StoragePath, "static")
	var files []staticFileInfo
	_ = filepath.WalkDir(staticDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(rec.StoragePath, path)
		rel = filepath.ToSlash(rel)
		ext := strings.ToLower(filepath.Ext(path))
		files = append(files, staticFileInfo{
			Path:    rel,
			Name:    d.Name(),
			Size:    info.Size(),
			IsImage: imageExts[ext],
			IsText:  textExts[ext],
		})
		return nil
	})
	if files == nil {
		files = []staticFileInfo{}
	}
	writeJSON(w, map[string]any{"files": files})
}

func (s *Server) handleStaticServe(w http.ResponseWriter, r *http.Request) {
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

	// chi wildcard: everything after /static/
	relPath := chi.URLParam(r, "*")
	// Sanitize: resolve, confirm still under StoragePath
	absBase, err := filepath.Abs(rec.StoragePath)
	if err != nil {
		http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
		return
	}
	target := filepath.Join(absBase, "static", filepath.FromSlash(relPath))
	absTarget, err := filepath.Abs(target)
	if err != nil || !strings.HasPrefix(absTarget, absBase+string(filepath.Separator)) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}

	f, err := os.Open(absTarget)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	ext := strings.ToLower(filepath.Ext(absTarget))
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}
