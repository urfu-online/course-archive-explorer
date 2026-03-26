package olx

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ParseCourse parses an unpacked OLX directory (root of export).
func ParseCourse(root string) (*Course, error) {
	root = filepath.Clean(root)
	courseXMLPath := filepath.Join(root, "course.xml")
	data, err := os.ReadFile(courseXMLPath)
	if err != nil {
		return nil, fmt.Errorf("read course.xml: %w", err)
	}
	var rootCourse courseXMLRoot
	if err := xml.Unmarshal(data, &rootCourse); err != nil {
		return nil, fmt.Errorf("parse course.xml: %w", err)
	}
	org := rootCourse.Org
	courseID := rootCourse.Course

	origPath := filepath.Join(root, "course", rootCourse.URLName+".xml")
	origData, err := os.ReadFile(origPath)
	if err != nil {
		return nil, fmt.Errorf("read course block: %w", err)
	}
	var courseBlock courseBlockXML
	if err := xml.Unmarshal(origData, &courseBlock); err != nil {
		return nil, fmt.Errorf("parse course block: %w", err)
	}
	displayName := strings.TrimSpace(courseBlock.DisplayName)

	c := &Course{
		DisplayName: displayName,
		Org:         org,
		CourseID:    courseID,
	}

	videoMeta := loadAllVideoMeta(root)

	for _, ch := range courseBlock.Chapters {
		chPath := filepath.Join(root, "chapter", ch.URLName+".xml")
		chData, err := os.ReadFile(chPath)
		if err != nil {
			continue
		}
		var chXML chapterXML
		if err := xml.Unmarshal(chData, &chXML); err != nil {
			continue
		}
		chapter := Chapter{
			ID:          ch.URLName,
			DisplayName: strings.TrimSpace(chXML.DisplayName),
			Sequentials: nil,
		}
		for _, sq := range chXML.Sequentials {
			sqPath := filepath.Join(root, "sequential", sq.URLName+".xml")
			sqData, err := os.ReadFile(sqPath)
			if err != nil {
				continue
			}
			var sqXML sequentialXML
			if err := xml.Unmarshal(sqData, &sqXML); err != nil {
				continue
			}
			seqDisp := strings.TrimSpace(sqXML.DisplayName)
			lp, _ := parseSequentialLesson(seqDisp)
			seq := Sequential{
				ID:           sq.URLName,
				DisplayName:  seqDisp,
				LessonPrefix: lp,
				Verticals:    nil,
			}
			for _, ve := range sqXML.Verticals {
				vPath := filepath.Join(root, "vertical", ve.URLName+".xml")
				vData, err := os.ReadFile(vPath)
				if err != nil {
					continue
				}
				var vXML verticalXML
				if err := xml.Unmarshal(vData, &vXML); err != nil {
					continue
				}
				vert := Vertical{
					ID:          ve.URLName,
					DisplayName: strings.TrimSpace(vXML.DisplayName),
					Components:  nil,
				}
				vert.Components = append(vert.Components, collectVerticalComponents(root, vXML, seqDisp, videoMeta)...)
				if len(vert.Components) > 0 {
					seq.Verticals = append(seq.Verticals, vert)
				}
			}
			if len(seq.Verticals) > 0 {
				chapter.Sequentials = append(chapter.Sequentials, seq)
			}
		}
		if len(chapter.Sequentials) > 0 {
			c.Chapters = append(c.Chapters, chapter)
		}
	}

	c.Flat = flattenComponents(c)
	enrichStats(root, c)
	return c, nil
}

type courseXMLRoot struct {
	XMLName  xml.Name `xml:"course"`
	URLName  string   `xml:"url_name,attr"`
	Org      string   `xml:"org,attr"`
	Course   string   `xml:"course,attr"`
}

type courseBlockXML struct {
	XMLName  xml.Name    `xml:"course"`
	DisplayName string   `xml:"display_name,attr"`
	Chapters []struct {
		URLName string `xml:"url_name,attr"`
	} `xml:"chapter"`
}

type chapterXML struct {
	DisplayName string `xml:"display_name,attr"`
	Sequentials []struct {
		URLName string `xml:"url_name,attr"`
	} `xml:"sequential"`
}

type sequentialXML struct {
	DisplayName string `xml:"display_name,attr"`
	Verticals   []struct {
		URLName string `xml:"url_name,attr"`
	} `xml:"vertical"`
}

type verticalXML struct {
	DisplayName      string     `xml:"display_name,attr"`
	Video            []namedRef `xml:"video"`
	HTML             []namedRef `xml:"html"`
	Problem          []namedRef `xml:"problem"`
	LibraryContent   []namedRef `xml:"library_content"`
	LTI              []namedRef `xml:"lti"`
	Discussion       []namedRef `xml:"discussion"`
	WordCloud        []namedRef `xml:"word_cloud"`
}

type namedRef struct {
	URLName string `xml:"url_name,attr"`
}

type videoMeta struct {
	DisplayName string
	EdxVideoID  string
	SourceURL   string
}

func loadAllVideoMeta(root string) map[string]videoMeta {
	dir := filepath.Join(root, "video")
	out := make(map[string]videoMeta)
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".xml") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var v struct {
			URLName     string `xml:"url_name,attr"`
			DisplayName string `xml:"display_name,attr"`
			EdxVideoID  string `xml:"edx_video_id,attr"`
			HTML5       string `xml:"html5_sources,attr"`
			Source      []struct {
				Src string `xml:"src,attr"`
			} `xml:"source"`
		}
		if xml.Unmarshal(data, &v) != nil {
			return nil
		}
		id := v.URLName
		if id == "" {
			id = strings.TrimSuffix(filepath.Base(path), ".xml")
		}
		src := ""
		if len(v.Source) > 0 {
			src = v.Source[0].Src
		}
		if src == "" {
			// parse html5_sources JSON-like
			src = firstMP4FromHTML5(v.HTML5)
		}
		out[id] = videoMeta{
			DisplayName: strings.TrimSpace(v.DisplayName),
			EdxVideoID:  strings.TrimSpace(v.EdxVideoID),
			SourceURL:   src,
		}
		return nil
	})
	return out
}

var reMP4 = regexp.MustCompile(`https?://[^"]+\.mp4`)

func firstMP4FromHTML5(s string) string {
	m := reMP4.FindString(s)
	return m
}

func collectVerticalComponents(root string, v verticalXML, seqDisp string, videoMeta map[string]videoMeta) []Component {
	var comps []Component
	addVideo := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		vm, ok := videoMeta[name]
		if !ok {
			vm = videoMeta[strings.ToLower(name)]
		}
		label := VideoLabel(vm.SourceURL, vm.DisplayName, seqDisp)
		c := Component{
			ID:          "video:" + name,
			Type:        "video",
			URLName:     name,
			DisplayName: vm.DisplayName,
			Label:       label,
			VideoURL:    vm.SourceURL,
			EdxVideoID:  vm.EdxVideoID,
		}
		if vm.EdxVideoID != "" {
			c.SubtitleRel = filepath.ToSlash(filepath.Join("static", vm.EdxVideoID+"-en.srt"))
		}
		comps = append(comps, c)
	}
	addHTML := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		c := Component{
			ID:          "html:" + name,
			Type:        "html",
			URLName:     name,
			DisplayName: name,
			HTMLRel:     filepath.ToSlash(filepath.Join("html", name+".html")),
		}
		if t := readHTMLDisplayName(root, name); t != "" {
			c.DisplayName = t
		}
		comps = append(comps, c)
	}
	addProblem := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		comps = append(comps, Component{
			ID:          "problem:" + name,
			Type:        "problem",
			URLName:     name,
			DisplayName: name,
			ProblemRel:  filepath.ToSlash(filepath.Join("problem", name+".xml")),
		})
	}
	addLib := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		comps = append(comps, Component{
			ID:          "library_content:" + name,
			Type:        "library_content",
			URLName:     name,
			DisplayName: name,
		})
	}
	for _, r := range v.Video {
		addVideo(r.URLName)
	}
	for _, r := range v.HTML {
		addHTML(r.URLName)
	}
	for _, r := range v.Problem {
		addProblem(r.URLName)
	}
	for _, r := range v.LibraryContent {
		addLib(r.URLName)
	}
	for _, r := range v.LTI {
		n := strings.TrimSpace(r.URLName)
		if n != "" {
			comps = append(comps, Component{ID: "lti:" + n, Type: "lti", URLName: n})
		}
	}
	for _, r := range v.Discussion {
		if r.URLName != "" {
			comps = append(comps, Component{ID: "discussion:" + r.URLName, Type: "discussion", URLName: r.URLName})
		}
	}
	for _, r := range v.WordCloud {
		if r.URLName != "" {
			comps = append(comps, Component{ID: "word_cloud:" + r.URLName, Type: "word_cloud", URLName: r.URLName})
		}
	}
	return comps
}

func readHTMLDisplayName(root, urlName string) string {
	p := filepath.Join(root, "html", urlName+".xml")
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	var h struct {
		DisplayName string `xml:"display_name,attr"`
	}
	if xml.Unmarshal(data, &h) != nil {
		return ""
	}
	return strings.TrimSpace(h.DisplayName)
}

func flattenComponents(c *Course) []Component {
	var flat []Component
	for _, ch := range c.Chapters {
		for _, sq := range ch.Sequentials {
			for _, v := range sq.Verticals {
				for _, comp := range v.Components {
					flat = append(flat, comp)
				}
			}
		}
	}
	return flat
}

func enrichStats(root string, c *Course) {
	st := &c.Stats
	for _, comp := range c.Flat {
		switch comp.Type {
		case "video":
			st.Videos++
			if comp.SubtitleRel != "" {
				if _, err := os.Stat(filepath.Join(root, comp.SubtitleRel)); err == nil {
					st.Subtitles++
				}
			}
		case "html":
			st.HTMLPages++
		case "problem":
			st.Problems++
		}
	}
	staticDir := filepath.Join(root, "static")
	_ = filepath.WalkDir(staticDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".srt" {
			return nil
		}
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
			st.Images++
		default:
			st.Assets++
		}
		return nil
	})
}

// CourseToJSON marshals course for DB storage.
func CourseToJSON(c *Course) ([]byte, error) {
	return json.Marshal(c)
}
