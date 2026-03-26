package olx

import (
	"fmt"
	"os"
	"path/filepath"
)

// FindOLXRoot returns the directory that directly contains course.xml (and course/).
// Archives may unzip as course.xml at top level, or inside one nested folder.
func FindOLXRoot(dest string) (string, error) {
	dest = filepath.Clean(dest)
	if hasCourseXML(dest) {
		return dest, nil
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub := filepath.Join(dest, e.Name())
		if hasCourseXML(sub) {
			return sub, nil
		}
	}
	// Deeper nesting (rare)
	if r, err := findCourseRootDeep(dest, 0); err == nil {
		return r, nil
	}
	return "", fmt.Errorf("course.xml not found under extracted path")
}

var errNotFound = fmt.Errorf("not found")

func findCourseRootDeep(dir string, depth int) (string, error) {
	if depth > 10 {
		return "", errNotFound
	}
	if hasCourseXML(dir) {
		return dir, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub := filepath.Join(dir, e.Name())
		if r, err := findCourseRootDeep(sub, depth+1); err == nil {
			return r, nil
		}
	}
	return "", errNotFound
}

func hasCourseXML(dir string) bool {
	st, err := os.Stat(filepath.Join(dir, "course.xml"))
	return err == nil && !st.IsDir()
}
