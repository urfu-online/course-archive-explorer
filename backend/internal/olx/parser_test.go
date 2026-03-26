package olx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCourse_Sample(t *testing.T) {
	root := os.Getenv("OLX_SAMPLE_ROOT")
	if root == "" {
		t.Skip("set OLX_SAMPLE_ROOT to unpacked OLX path")
	}
	c, err := ParseCourse(root)
	if err != nil {
		t.Fatal(err)
	}
	if c.DisplayName == "" {
		t.Fatal("empty display name")
	}
	if len(c.Flat) == 0 {
		t.Fatal("expected some components")
	}
	t.Logf("chapters=%d flat=%d", len(c.Chapters), len(c.Flat))
}

func TestParseCourse_WorkspaceCourse(t *testing.T) {
	// ../../.. from internal/olx -> course-archive-explorer, need ../../../course from repo
	// Test runs from package dir: internal/olx
	wd, _ := os.Getwd()
	// try ../../../course (if course-archive-explorer is sibling to course)
	candidate := filepath.Join(wd, "..", "..", "..", "..")
	if _, err := os.Stat(filepath.Join(candidate, "course.xml")); err != nil {
		t.Skip("no sample course at ", candidate)
	}
	c, err := ParseCourse(candidate)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Flat) < 1 {
		t.Fatalf("flat=%d", len(c.Flat))
	}
}
