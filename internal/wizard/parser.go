package wizard

import (
	"fmt"
	"regexp"
	"strings"
)

// Document is the parsed representation of a Markdown wizard.
type Document struct {
	Pages  []Page  `json:"pages"`
	Source string  `json:"source"`
	Fields []Field `json:"fields"`
}

// Page is one screen in a wizard. Source contains the Markdown for this page,
// excluding the page-break line.
type Page struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Nodes  []Node `json:"nodes"`
	Source string `json:"source"`
}

// Node is a renderable piece of a wizard page.
type Node struct {
	Type             string `json:"type"`
	Text             string `json:"text"`
	Path             string `json:"path"`
	TaskID           string `json:"taskId"`
	Level            int    `json:"level"`
	CheckedByDefault bool   `json:"checkedByDefault"`
}

// Field describes the UI associated with an input path.
type Field struct {
	Path        string `json:"path"`
	Label       string `json:"label"`
	Kind        string `json:"kind"`
	Placeholder string `json:"placeholder"`
	Required    bool   `json:"required"`
}

var (
	inputLinePattern   = regexp.MustCompile(`^\s*\{\{\s*([^{}]+?)\s*\}\}\s*$`)
	valueLinePattern   = regexp.MustCompile(`^\s*\[\[\s*([^\[\]]+?)\s*\]\]\s*$`)
	inlineValuePattern = regexp.MustCompile(`\[\[\s*([^\[\]]+?)\s*\]\]`)
	taskPattern        = regexp.MustCompile(`^\s*-\s+\[([ xX])\]\s*(.*)$`)
)

var fieldDefinitions = map[string]Field{
	"course.name": {
		Path:        "course.name",
		Label:       "講習会名",
		Kind:        "text",
		Placeholder: "例: Go入門講習会",
		Required:    false,
	},
	"course.description": {
		Path:        "course.description",
		Label:       "内容",
		Kind:        "textarea",
		Placeholder: "この講習会で扱う内容を入力してください",
		Required:    false,
	},
	"course.target": {
		Path:        "course.target",
		Label:       "対象者",
		Kind:        "textarea",
		Placeholder: "参加してほしい人を入力してください",
		Required:    false,
	},
	"course.goal": {
		Path:        "course.goal",
		Label:       "受講後のゴール",
		Kind:        "textarea",
		Placeholder: "受講後にできるようになってほしいことを入力してください",
		Required:    false,
	},
	"course.datetime": {
		Path:        "course.datetime",
		Label:       "開催日時",
		Kind:        "datetime-local",
		Placeholder: "",
		Required:    false,
	},
	"course.location": {
		Path:        "course.location",
		Label:       "開催場所",
		Kind:        "text",
		Placeholder: "例: 部室 またはオンライン",
		Required:    false,
	},
}

type sourceLine struct {
	text   string
	number int
}

type pageSource struct {
	lines     []sourceLine
	startLine int
}

type fence struct {
	length   int
	info     string
	openLine int
}

// Parse parses the deliberately small Markdown-based wizard DSL.
func Parse(source string) (Document, error) {
	document := Document{Source: source, Pages: []Page{}, Fields: []Field{}}
	pageSources, err := splitPages(source)
	if err != nil {
		return Document{}, err
	}

	seenFields := make(map[string]bool)
	for i, pageSource := range pageSources {
		page, fieldPaths, err := parsePage(pageSource, i+1)
		if err != nil {
			return Document{}, err
		}
		document.Pages = append(document.Pages, page)
		for _, path := range fieldPaths {
			if seenFields[path] {
				continue
			}
			seenFields[path] = true
			document.Fields = append(document.Fields, fieldDefinitions[path])
		}
	}

	return document, nil
}

func splitPages(source string) ([]pageSource, error) {
	rawLines := strings.Split(source, "\n")
	pages := make([]pageSource, 0, 3)
	current := pageSource{startLine: 1}
	var activeFence *fence

	for i, rawLine := range rawLines {
		lineNumber := i + 1
		line := strings.TrimSuffix(rawLine, "\r")

		if activeFence != nil {
			current.lines = append(current.lines, sourceLine{text: rawLine, number: lineNumber})
			if isFenceClose(line, activeFence.length) {
				activeFence = nil
			}
			continue
		}

		if length, info, ok := parseFenceOpen(line); ok {
			current.lines = append(current.lines, sourceLine{text: rawLine, number: lineNumber})
			activeFence = &fence{length: length, info: info, openLine: lineNumber}
			continue
		}

		if strings.TrimSpace(line) == "---" {
			pages = append(pages, current)
			current = pageSource{startLine: lineNumber + 1}
			continue
		}

		current.lines = append(current.lines, sourceLine{text: rawLine, number: lineNumber})
	}

	if activeFence != nil {
		return nil, fmt.Errorf("line %d: unclosed code fence", activeFence.openLine)
	}
	pages = append(pages, current)
	return pages, nil
}

func parsePage(source pageSource, pageNumber int) (Page, []string, error) {
	page := Page{
		ID:     fmt.Sprintf("page-%d", pageNumber),
		Nodes:  []Node{},
		Source: pageSourceText(source.lines),
	}
	fieldPaths := make([]string, 0)
	taskNumber := 0
	paragraphLines := make([]string, 0)

	flushParagraph := func() {
		if len(paragraphLines) == 0 {
			return
		}
		page.Nodes = append(page.Nodes, Node{Type: "paragraph", Text: strings.Join(paragraphLines, "\n")})
		paragraphLines = paragraphLines[:0]
	}

	for i := 0; i < len(source.lines); i++ {
		rawLine := source.lines[i]
		line := strings.TrimSuffix(rawLine.text, "\r")

		if length, info, ok := parseFenceOpen(line); ok {
			flushParagraph()
			contentLines := make([]string, 0)
			openLine := rawLine.number
			i++
			for ; i < len(source.lines); i++ {
				candidate := strings.TrimSuffix(source.lines[i].text, "\r")
				if isFenceClose(candidate, length) {
					break
				}
				if info == "copy" {
					if err := validateInlineValues(candidate, source.lines[i].number); err != nil {
						return Page{}, nil, err
					}
				}
				contentLines = append(contentLines, candidate)
			}
			if i == len(source.lines) {
				return Page{}, nil, fmt.Errorf("line %d: unclosed code fence", openLine)
			}
			nodeType := "code"
			if info == "copy" {
				nodeType = "copy"
			}
			page.Nodes = append(page.Nodes, Node{Type: nodeType, Text: strings.Join(contentLines, "\n")})
			continue
		}

		if strings.TrimSpace(line) == "" {
			flushParagraph()
			continue
		}

		if level, text, ok := parseHeading(line); ok {
			flushParagraph()
			if err := validateInlineValues(text, rawLine.number); err != nil {
				return Page{}, nil, err
			}
			page.Nodes = append(page.Nodes, Node{Type: "heading", Text: text, Level: level})
			if level == 1 && page.Title == "" {
				page.Title = text
			}
			continue
		}

		if matches := inputLinePattern.FindStringSubmatch(line); matches != nil {
			flushParagraph()
			path := strings.TrimSpace(matches[1])
			if err := validatePath(path, rawLine.number); err != nil {
				return Page{}, nil, err
			}
			page.Nodes = append(page.Nodes, Node{Type: "input", Path: path})
			fieldPaths = append(fieldPaths, path)
			continue
		}

		if matches := valueLinePattern.FindStringSubmatch(line); matches != nil {
			flushParagraph()
			path := strings.TrimSpace(matches[1])
			if err := validatePath(path, rawLine.number); err != nil {
				return Page{}, nil, err
			}
			page.Nodes = append(page.Nodes, Node{Type: "value", Path: path})
			continue
		}

		if matches := taskPattern.FindStringSubmatch(line); matches != nil {
			flushParagraph()
			text := matches[2]
			if err := validateInlineValues(text, rawLine.number); err != nil {
				return Page{}, nil, err
			}
			taskNumber++
			checked := matches[1] == "x" || matches[1] == "X"
			page.Nodes = append(page.Nodes, Node{
				Type:             "task",
				Text:             text,
				TaskID:           fmt.Sprintf("page-%d-task-%d", pageNumber, taskNumber),
				CheckedByDefault: checked,
			})
			continue
		}

		if err := validateInlineValues(line, rawLine.number); err != nil {
			return Page{}, nil, err
		}
		paragraphLines = append(paragraphLines, line)
	}
	flushParagraph()

	if page.Title == "" {
		return Page{}, nil, fmt.Errorf("line %d: page %d is missing an H1 heading", source.startLine, pageNumber)
	}
	return page, fieldPaths, nil
}

func pageSourceText(lines []sourceLine) string {
	parts := make([]string, len(lines))
	for i, line := range lines {
		parts[i] = line.text
	}
	return strings.Trim(strings.Join(parts, "\n"), "\r\n")
}

func parseFenceOpen(line string) (int, string, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	length := countLeadingBackticks(trimmed)
	if length < 3 {
		return 0, "", false
	}
	info := strings.TrimSpace(trimmed[length:])
	return length, info, true
}

func isFenceClose(line string, minimumLength int) bool {
	trimmed := strings.TrimLeft(line, " \t")
	length := countLeadingBackticks(trimmed)
	return length >= minimumLength && strings.TrimSpace(trimmed[length:]) == ""
}

func countLeadingBackticks(value string) int {
	for i := 0; i < len(value); i++ {
		if value[i] != '`' {
			return i
		}
	}
	return len(value)
}

func parseHeading(line string) (int, string, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	level := 0
	for level < len(trimmed) && level < 6 && trimmed[level] == '#' {
		level++
	}
	if level == 0 || (len(trimmed) > level && trimmed[level] != ' ' && trimmed[level] != '\t') {
		return 0, "", false
	}
	text := strings.TrimSpace(trimmed[level:])
	return level, text, true
}

func validateInlineValues(text string, lineNumber int) error {
	for _, match := range inlineValuePattern.FindAllStringSubmatch(text, -1) {
		if err := validatePath(strings.TrimSpace(match[1]), lineNumber); err != nil {
			return err
		}
	}
	return nil
}

func validatePath(path string, lineNumber int) error {
	if _, ok := fieldDefinitions[path]; !ok {
		return fmt.Errorf("line %d: unknown path %q", lineNumber, path)
	}
	return nil
}
