package olx

// Course is the full parsed OLX tree + stats for API/JSON.
type Course struct {
	DisplayName string       `json:"display_name"`
	Org         string       `json:"org"`
	CourseID    string       `json:"course_id"`
	Chapters    []Chapter    `json:"chapters"`
	Stats       CourseStats  `json:"stats"`
	Flat        []Component  `json:"flat,omitempty"` // all leaf components for selection
}

type CourseStats struct {
	Videos     int `json:"videos"`
	Subtitles  int `json:"subtitles"`
	HTMLPages  int `json:"html_pages"`
	Problems   int `json:"problems"`
	Images     int `json:"images"`
	Assets     int `json:"assets"`
}

type Chapter struct {
	ID          string        `json:"id"`
	DisplayName string        `json:"display_name"`
	Sequentials []Sequential  `json:"sequentials"`
}

type Sequential struct {
	ID           string     `json:"id"`
	DisplayName  string     `json:"display_name"`
	LessonPrefix string     `json:"lesson_prefix,omitempty"`
	Verticals    []Vertical `json:"verticals"`
}

type Vertical struct {
	ID          string       `json:"id"`
	DisplayName string       `json:"display_name"`
	Components  []Component  `json:"components"`
}

// Component is a single exportable unit (video, html, problem, etc.).
type Component struct {
	ID           string `json:"id"`
	Type         string `json:"type"` // video, html, problem, library_content, other
	URLName      string `json:"url_name"`
	DisplayName  string `json:"display_name"`
	Label        string `json:"label,omitempty"` // human-readable for filenames
	VideoURL     string `json:"video_url,omitempty"`
	EdxVideoID   string `json:"edx_video_id,omitempty"`
	SubtitleRel  string `json:"subtitle_rel,omitempty"` // static/foo-en.srt
	HTMLRel      string `json:"html_rel,omitempty"`
	ProblemRel   string `json:"problem_rel,omitempty"`
	AssetRel     string `json:"asset_rel,omitempty"` // for static non-subtitle
	Category     string `json:"category,omitempty"`    // image, document, other
}
