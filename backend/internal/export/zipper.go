package export

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/course-archive-explorer/backend/internal/olx"
)

// Request describes what to include in the export archive.
type Request struct {
	Categories []string `json:"categories"`
	Items      []string `json:"items"` // component IDs; empty = all matching categories
}

// BuildZIP creates an in-memory zip from course root and parsed tree.
func BuildZIP(root string, course *olx.Course, req Request) ([]byte, string, error) {
	root = filepath.Clean(root)
	itemSet := make(map[string]struct{})
	for _, id := range req.Items {
		itemSet[strings.TrimSpace(id)] = struct{}{}
	}
	useFilter := len(itemSet) > 0
	catSet := make(map[string]struct{})
	for _, c := range req.Categories {
		catSet[strings.ToLower(strings.TrimSpace(c))] = struct{}{}
	}
	if len(catSet) == 0 {
		return nil, "", fmt.Errorf("no categories selected")
	}

	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	matches := func(comp olx.Component) bool {
		if useFilter {
			_, ok := itemSet[comp.ID]
			return ok
		}
		return true
	}

	// course_structure
	if _, ok := catSet["course_structure"]; ok {
		data, err := json.MarshalIndent(course, "", "  ")
		if err != nil {
			zw.Close()
			return nil, "", err
		}
		w, _ := zw.Create("course_structure.json")
		_, _ = w.Write(data)
	}

	// video_urls.txt
	if _, ok := catSet["video_urls"]; ok {
		var lines []string
		for _, comp := range course.Flat {
			if comp.Type != "video" {
				continue
			}
			if !matches(comp) {
				continue
			}
			if comp.VideoURL != "" {
				lines = append(lines, comp.Label+"\t"+comp.VideoURL)
			}
		}
		w, _ := zw.Create("video_urls.txt")
		_, _ = w.Write([]byte(strings.Join(lines, "\n")))
	}

	// subtitles
	if _, ok := catSet["subtitles"]; ok {
		for _, comp := range course.Flat {
			if comp.Type != "video" || comp.SubtitleRel == "" {
				continue
			}
			if !matches(comp) {
				continue
			}
			src := filepath.Join(root, comp.SubtitleRel)
			if _, err := os.Stat(src); err != nil {
				continue
			}
			name := comp.Label
			if name == "" {
				name = comp.EdxVideoID
			}
			name = sanitizeZipName(name) + ".srt"
			w, err := zw.Create(filepath.Join("subtitles", name))
			if err != nil {
				continue
			}
			f, err := os.Open(src)
			if err != nil {
				continue
			}
			_, _ = io.Copy(w, f)
			f.Close()
		}
	}

	// html_content
	if _, ok := catSet["html_content"]; ok {
		for _, comp := range course.Flat {
			if comp.Type != "html" || comp.HTMLRel == "" {
				continue
			}
			if !matches(comp) {
				continue
			}
			src := filepath.Join(root, comp.HTMLRel)
			addFile(zw, src, filepath.Join("html", filepath.Base(comp.HTMLRel)))
		}
	}

	// problems
	if _, ok := catSet["problems"]; ok {
		for _, comp := range course.Flat {
			if comp.Type != "problem" || comp.ProblemRel == "" {
				continue
			}
			if !matches(comp) {
				continue
			}
			src := filepath.Join(root, comp.ProblemRel)
			addFile(zw, src, filepath.Join("problems", filepath.Base(comp.ProblemRel)))
		}
	}

	// images + static_assets
	imgExt := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true}
	if _, ok := catSet["images"]; ok {
		_ = filepath.WalkDir(filepath.Join(root, "static"), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if !imgExt[ext] {
				return nil
			}
			addFile(zw, path, filepath.Join("static_images", filepath.Base(path)))
			return nil
		})
	}
	if _, ok := catSet["static_assets"]; ok {
		_ = filepath.WalkDir(filepath.Join(root, "static"), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".srt" || imgExt[ext] {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			addFile(zw, path, filepath.Join("static_assets", filepath.ToSlash(rel)))
			return nil
		})
	}

	if err := zw.Close(); err != nil {
		return nil, "", err
	}
	filename := sanitizeZipName(course.DisplayName) + "_export.zip"
	if filename == "_export.zip" {
		filename = "course_export.zip"
	}
	return buf.Bytes(), filename, nil
}

func addFile(zw *zip.Writer, diskPath, zipPath string) {
	data, err := os.ReadFile(diskPath)
	if err != nil {
		return
	}
	w, err := zw.Create(zipPath)
	if err != nil {
		return
	}
	_, _ = w.Write(data)
}

func sanitizeZipName(s string) string {
	s = strings.TrimSpace(s)
	repl := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "'", "<", "", ">", "", "|", "",
	)
	return strings.TrimSpace(repl.Replace(s))
}
