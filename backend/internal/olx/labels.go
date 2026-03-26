package olx

import (
	"path"
	"regexp"
	"strings"
)

var (
	reLessonMP4     = regexp.MustCompile(`(?i)/([^/]+)_([\d.]+)\.mp4$`)
	reScreencastMP4 = regexp.MustCompile(`(?i)/([^/]+)_(\d+)_screencast\.mp4$`)
	reHexMP4        = regexp.MustCompile(`(?i)/([a-f0-9]{32})\.mp4$`)
)

// VideoLabel computes export filename base (without .srt) for a video block.
func VideoLabel(sourceURL, videoDisplayName, sequentialDisplayName string) string {
	videoDisplayName = strings.TrimSpace(videoDisplayName)
	seq := strings.TrimSpace(sequentialDisplayName)

	// Screencast with lesson number in URL (CYBERSECURITYEN style)
	if reScreencastMP4.MatchString(sourceURL) {
		labNum, labTitle := parseSequentialLab(seq)
		if labNum != "" {
			return sanitizeFilename(labNum + " Lab - " + labTitle)
		}
	}

	// Lesson URL with numeric prefix in filename
	if m := reLessonMP4.FindStringSubmatch(sourceURL); len(m) == 3 {
		num := strings.TrimSuffix(m[2], ".")
		title := videoDisplayName
		if strings.EqualFold(title, "video") {
			title = stripLeadingLessonNumber(seq)
		}
		return sanitizeFilename(num + " - " + title)
	}

	// Hex URL or other — derive from sequential (MLENERGYEN style)
	num, seqTitle := parseSequentialLesson(seq)
	if isGenericVideo(videoDisplayName) {
		if strings.EqualFold(videoDisplayName, "screencast") {
			labNum, labTitle := parseSequentialLab(seq)
			if labNum != "" {
				return sanitizeFilename(labNum + " Lab - " + labTitle)
			}
		}
		title := seqTitle
		if num != "" {
			return sanitizeFilename(num + " - " + title)
		}
		return sanitizeFilename(title)
	}
	if num != "" {
		return sanitizeFilename(num + " - " + videoDisplayName)
	}
	if videoDisplayName != "" {
		return sanitizeFilename(videoDisplayName)
	}
	return sanitizeFilename(stripLeadingLessonNumber(seq))
}

func parseSequentialLesson(seq string) (string, string) {
	seq = strings.TrimSpace(seq)
	re := regexp.MustCompile(`^(\d+\.\d+(?:\.\d+)?)\.*\s*(.*)$`)
	if m := re.FindStringSubmatch(seq); len(m) == 3 {
		return strings.TrimSuffix(m[1], "."), strings.TrimSpace(m[2])
	}
	return "", seq
}

func parseSequentialLab(seq string) (string, string) {
	seq = strings.TrimSpace(seq)
	re := regexp.MustCompile(`(?i)^Laboratory session\s+([IVX]+)\.\s*(.*)$`)
	if m := re.FindStringSubmatch(seq); len(m) == 3 {
		return "Lab " + strings.ToUpper(m[1]), strings.TrimSpace(m[2])
	}
	return "", ""
}

func stripLeadingLessonNumber(seq string) string {
	s := strings.TrimSpace(seq)
	re := regexp.MustCompile(`^[\d.]+\.\s*`)
	return strings.TrimSpace(re.ReplaceAllString(s, ""))
}

func isGenericVideo(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "screencast" || s == "video" || s == ""
}

func sanitizeFilename(s string) string {
	s = strings.TrimSpace(s)
	repl := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "",
	)
	s = repl.Replace(s)
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

// SourceFilename returns basename of mp4 URL.
func SourceFilename(src string) string {
	if src == "" {
		return ""
	}
	return path.Base(strings.Split(src, "?")[0])
}

// IsHexVideoURL true if URL ends with 32 hex .mp4.
func IsHexVideoURL(src string) bool {
	return reHexMP4.MatchString(src)
}
