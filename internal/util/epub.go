package util

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// EpubChapter represents a single chapter parsed from an EPUB.
type EpubChapter struct {
	Title       string
	ContentHTML string
	Order       int
}

// EpubParseResult is the result of parsing an EPUB file.
type EpubParseResult struct {
	Title      string
	Author     string
	CoverImage []byte
	CoverName  string
	Chapters   []EpubChapter
}

// ParseEpub parses an EPUB file from raw bytes.
func ParseEpub(data []byte) (*EpubParseResult, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("invalid epub zip: %w", err)
	}

	// 1. Find container.xml → get OPF path
	opfPath, err := findOPFPath(r)
	if err != nil {
		return nil, err
	}

	// 2. Parse OPF
	opfDir := filepath.Dir(opfPath)
	opf, err := readXMLFile[opfDocument](r, opfPath)
	if err != nil {
		return nil, fmt.Errorf("parse opf: %w", err)
	}

	result := &EpubParseResult{
		Title:  opf.Metadata.Title,
		Author: opf.Metadata.Creator,
	}

	// Build manifest map: id → href
	manifest := map[string]string{}
	for _, item := range opf.Manifest.Items {
		manifest[item.ID] = item.Href
	}

	// 3. Extract cover image
	for _, item := range opf.Manifest.Items {
		if strings.Contains(item.Properties, "cover-image") ||
			strings.Contains(item.ID, "cover") {
			imgPath := joinEpubPath(opfDir, item.Href)
			if img := readFileBytes(r, imgPath); img != nil {
				result.CoverImage = img
				result.CoverName = filepath.Base(item.Href)
			}
			break
		}
	}

	// 4. Parse chapters in spine order
	for i, itemRef := range opf.Spine.ItemRefs {
		href, ok := manifest[itemRef.IDRef]
		if !ok {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(href), ".html") &&
			!strings.HasSuffix(strings.ToLower(href), ".xhtml") {
			continue
		}

		filePath := joinEpubPath(opfDir, href)
		content := readFileString(r, filePath)
		if content == "" {
			continue
		}

		title := extractTitle(content)
		if title == "" {
			title = fmt.Sprintf("Chapter %d", i+1)
		}

		result.Chapters = append(result.Chapters, EpubChapter{
			Title:       title,
			ContentHTML: sanitizeHTML(content),
			Order:       i + 1,
		})
	}

	return result, nil
}

// ─── XML structures ───────────────────────────────────────────────────────────

type opfDocument struct {
	Metadata opfMetadata `xml:"metadata"`
	Manifest opfManifest `xml:"manifest"`
	Spine    opfSpine    `xml:"spine"`
}

type opfMetadata struct {
	Title   string `xml:"title"`
	Creator string `xml:"creator"`
}

type opfManifest struct {
	Items []opfItem `xml:"item"`
}

type opfItem struct {
	ID         string `xml:"id,attr"`
	Href       string `xml:"href,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr"`
}

type opfSpine struct {
	ItemRefs []opfItemRef `xml:"itemref"`
}

type opfItemRef struct {
	IDRef string `xml:"idref,attr"`
}

type containerXML struct {
	RootFiles []struct {
		FullPath string `xml:"full-path,attr"`
	} `xml:"rootfiles>rootfile"`
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func findOPFPath(r *zip.Reader) (string, error) {
	container, err := readXMLFile[containerXML](r, "META-INF/container.xml")
	if err != nil {
		return "", fmt.Errorf("missing container.xml: %w", err)
	}
	if len(container.RootFiles) == 0 {
		return "", fmt.Errorf("no rootfile in container.xml")
	}
	return container.RootFiles[0].FullPath, nil
}

func readXMLFile[T any](r *zip.Reader, path string) (*T, error) {
	f := findZipFile(r, path)
	if f == nil {
		return nil, fmt.Errorf("file not found in epub: %s", path)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	var result T
	if err := xml.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func readFileBytes(r *zip.Reader, path string) []byte {
	f := findZipFile(r, path)
	if f == nil {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	return data
}

func readFileString(r *zip.Reader, path string) string {
	data := readFileBytes(r, path)
	if data == nil {
		return ""
	}
	return string(data)
}

func findZipFile(r *zip.Reader, path string) *zip.File {
	path = filepath.ToSlash(path)
	for _, f := range r.File {
		if filepath.ToSlash(f.Name) == path {
			return f
		}
	}
	return nil
}

func joinEpubPath(dir, href string) string {
	if dir == "." || dir == "" {
		return href
	}
	return filepath.ToSlash(filepath.Join(dir, href))
}

// extractTitle pulls the first <h1>/<h2>/<title> from HTML.
func extractTitle(html string) string {
	for _, tag := range []string{"<title>", "<h1>", "<h2>"} {
		end := strings.Replace(tag, "<", "</", 1)
		s := strings.Index(strings.ToLower(html), tag)
		e := strings.Index(strings.ToLower(html), end)
		if s >= 0 && e > s {
			raw := html[s+len(tag) : e]
			raw = stripTags(raw)
			if t := strings.TrimSpace(raw); t != "" {
				return t
			}
		}
	}
	return ""
}

// sanitizeHTML does minimal cleanup — strip <script>/<style>, keep body content.
func sanitizeHTML(html string) string {
	lower := strings.ToLower(html)

	// Extract body content if present
	bs := strings.Index(lower, "<body")
	be := strings.Index(lower, "</body>")
	if bs >= 0 && be > bs {
		// Find end of opening body tag
		bo := strings.Index(html[bs:], ">")
		if bo >= 0 {
			html = html[bs+bo+1 : be]
		}
	}

	// Remove script and style blocks
	html = removeTagBlock(html, "script")
	html = removeTagBlock(html, "style")
	return strings.TrimSpace(html)
}

func removeTagBlock(html, tag string) string {
	lower := strings.ToLower(html)
	open := "<" + tag
	close := "</" + tag + ">"
	var b strings.Builder
	i := 0
	for {
		s := strings.Index(strings.ToLower(html[i:]), open)
		if s < 0 {
			b.WriteString(html[i:])
			break
		}
		b.WriteString(html[i : i+s])
		e := strings.Index(strings.ToLower(lower[i+s:]), close)
		if e < 0 {
			break
		}
		i = i + s + e + len(close)
	}
	return b.String()
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return b.String()
}
