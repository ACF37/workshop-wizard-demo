package wizard

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestParseDocument(t *testing.T) {
	source := strings.TrimSpace(`
# 企画する

## 講習会名

{{ course.name }}

入力した名前は [[ course.name ]] です。

- [ ] [[ course.name ]] の概要を決める
- [x] 開催意思を確認する

---

# 告知する

[[ course.name ]]

` + "```copy" + `
[[ course.name ]] を開催します！
` + "```" + `
`)

	document, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if document.Source != source {
		t.Fatal("Document.Source did not preserve the source")
	}
	if len(document.Pages) != 2 {
		t.Fatalf("len(Pages) = %d, want 2", len(document.Pages))
	}
	if document.Pages[0].ID != "page-1" || document.Pages[0].Title != "企画する" {
		t.Fatalf("first page = %#v", document.Pages[0])
	}
	if document.Pages[1].ID != "page-2" || document.Pages[1].Title != "告知する" {
		t.Fatalf("second page = %#v", document.Pages[1])
	}
	if !strings.Contains(document.Pages[0].Source, "{{ course.name }}") {
		t.Fatalf("Page.Source = %q", document.Pages[0].Source)
	}
	if strings.Contains(document.Pages[0].Source, "---") {
		t.Fatal("Page.Source contains the page break")
	}

	wantTypes := []string{"heading", "heading", "input", "paragraph", "task", "task"}
	gotTypes := nodeTypes(document.Pages[0].Nodes)
	if !reflect.DeepEqual(gotTypes, wantTypes) {
		t.Fatalf("node types = %#v, want %#v", gotTypes, wantTypes)
	}
	paragraph := document.Pages[0].Nodes[3]
	if paragraph.Text != "入力した名前は [[ course.name ]] です。" {
		t.Fatalf("inline value text = %q", paragraph.Text)
	}
	firstTask := document.Pages[0].Nodes[4]
	if firstTask.TaskID != "page-1-task-1" || firstTask.CheckedByDefault {
		t.Fatalf("first task = %#v", firstTask)
	}
	secondTask := document.Pages[0].Nodes[5]
	if secondTask.TaskID != "page-1-task-2" || !secondTask.CheckedByDefault {
		t.Fatalf("second task = %#v", secondTask)
	}

	secondPageTypes := nodeTypes(document.Pages[1].Nodes)
	if !reflect.DeepEqual(secondPageTypes, []string{"heading", "value", "copy"}) {
		t.Fatalf("second page node types = %#v", secondPageTypes)
	}
	if got := document.Pages[1].Nodes[1].Path; got != "course.name" {
		t.Fatalf("value path = %q", got)
	}
	if got := document.Pages[1].Nodes[2].Text; got != "[[ course.name ]] を開催します！" {
		t.Fatalf("copy text = %q", got)
	}

	if len(document.Fields) != 1 || document.Fields[0].Path != "course.name" {
		t.Fatalf("Fields = %#v", document.Fields)
	}
}

func TestParseFieldsAreUniqueAndInInputOrder(t *testing.T) {
	source := `# Page
{{ course.target }}
{{ course.name }}
{{ course.target }}`
	document, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := []Field{fieldDefinitions["course.target"], fieldDefinitions["course.name"]}
	if !reflect.DeepEqual(document.Fields, want) {
		t.Fatalf("Fields = %#v, want %#v", document.Fields, want)
	}
}

func TestInputMustOccupyWholeLine(t *testing.T) {
	document, err := Parse("# Page\n名前: {{ course.name }}")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := document.Pages[0].Nodes[1]; got.Type != "paragraph" || got.Text != "名前: {{ course.name }}" {
		t.Fatalf("node = %#v", got)
	}
	if len(document.Fields) != 0 {
		t.Fatalf("Fields = %#v, want none", document.Fields)
	}
}

func TestCompactValueSyntaxInHeadings(t *testing.T) {
	source := "# [[course.name]]\n## [[course.name]]\n### 対象: [[course.target]]"
	document, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	page := document.Pages[0]
	if page.Title != "[[course.name]]" {
		t.Fatalf("Page.Title = %q", page.Title)
	}
	want := []Node{
		{Type: "heading", Text: "[[course.name]]", Level: 1},
		{Type: "heading", Text: "[[course.name]]", Level: 2},
		{Type: "heading", Text: "対象: [[course.target]]", Level: 3},
	}
	if !reflect.DeepEqual(page.Nodes, want) {
		t.Fatalf("Nodes = %#v, want %#v", page.Nodes, want)
	}
}

func TestVariableLengthFencesAndLiteralCode(t *testing.T) {
	source := "# Page\n\n````copy\n外側では [[ course.name ]] を展開する\n``` は本文\n````\n\n```go\n[[ course.unknown ]]\n---\n```"
	document, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(document.Pages) != 1 {
		t.Fatalf("len(Pages) = %d, want 1", len(document.Pages))
	}
	if got := nodeTypes(document.Pages[0].Nodes); !reflect.DeepEqual(got, []string{"heading", "copy", "code"}) {
		t.Fatalf("node types = %#v", got)
	}
	if got := document.Pages[0].Nodes[1].Text; !strings.Contains(got, "``` は本文") {
		t.Fatalf("copy text = %q", got)
	}
	if got := document.Pages[0].Nodes[2].Text; got != "[[ course.unknown ]]\n---" {
		t.Fatalf("code text = %q", got)
	}
}

func TestTaskIDsRestartForEachPage(t *testing.T) {
	source := "# One\n- [ ] A\n---\n# Two\n- [ ] B"
	document, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := document.Pages[0].Nodes[1].TaskID; got != "page-1-task-1" {
		t.Fatalf("first ID = %q", got)
	}
	if got := document.Pages[1].Nodes[1].TaskID; got != "page-2-task-1" {
		t.Fatalf("second ID = %q", got)
	}
}

func TestAllowedPaths(t *testing.T) {
	paths := []string{
		"course.name",
		"course.description",
		"course.target",
		"course.goal",
		"course.datetime",
		"course.location",
	}
	var source strings.Builder
	source.WriteString("# Page\n")
	for _, path := range paths {
		source.WriteString("{{ ")
		source.WriteString(path)
		source.WriteString(" }}\n")
	}
	document, err := Parse(source.String())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(document.Fields) != len(paths) {
		t.Fatalf("len(Fields) = %d, want %d", len(document.Fields), len(paths))
	}
}

func TestErrorsIncludeLineNumber(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantError string
	}{
		{
			name:      "unknown input path",
			source:    "# Page\n\n{{ course.owner }}",
			wantError: `line 3: unknown path "course.owner"`,
		},
		{
			name:      "unknown inline value path",
			source:    "# Page\n\nOwner: [[ course.owner ]]",
			wantError: `line 3: unknown path "course.owner"`,
		},
		{
			name:      "unknown copy value path",
			source:    "# Page\n```copy\n[[ run.note ]]\n```",
			wantError: `line 3: unknown path "run.note"`,
		},
		{
			name:      "missing first H1",
			source:    "## Not H1\nText",
			wantError: "line 1: page 1 is missing an H1 heading",
		},
		{
			name:      "missing second H1",
			source:    "# First\n---\nText",
			wantError: "line 3: page 2 is missing an H1 heading",
		},
		{
			name:      "unclosed fence",
			source:    "# Page\n\n```copy\ntext",
			wantError: "line 3: unclosed code fence",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.source)
			if err == nil || err.Error() != test.wantError {
				t.Fatalf("Parse() error = %v, want %q", err, test.wantError)
			}
		})
	}
}

func TestJSONTags(t *testing.T) {
	document, err := Parse("# Page\n{{ course.name }}")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	jsonText := string(data)
	for _, key := range []string{
		`"pages"`, `"source"`, `"fields"`, `"id"`, `"title"`, `"nodes"`,
		`"type"`, `"text"`, `"path"`, `"taskId"`, `"level"`,
		`"checkedByDefault"`, `"label"`, `"kind"`, `"placeholder"`, `"required"`,
	} {
		if !strings.Contains(jsonText, key) {
			t.Errorf("marshaled JSON %s does not contain %s", jsonText, key)
		}
	}
}

func TestWorkshopContent(t *testing.T) {
	source, err := os.ReadFile("../../content/workshop.md")
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	document, err := Parse(string(source))
	if err != nil {
		t.Fatalf("Parse(workshop.md) error = %v", err)
	}

	wantTitles := []string{"講習会の企画", "各所へ連絡しよう！", "告知する"}
	if len(document.Pages) != len(wantTitles) {
		t.Fatalf("len(Pages) = %d, want %d", len(document.Pages), len(wantTitles))
	}
	for i, wantTitle := range wantTitles {
		if document.Pages[i].Title != wantTitle {
			t.Errorf("Pages[%d].Title = %q, want %q", i, document.Pages[i].Title, wantTitle)
		}
	}
	if len(document.Fields) != len(fieldDefinitions) {
		t.Fatalf("len(Fields) = %d, want %d", len(document.Fields), len(fieldDefinitions))
	}
	for _, field := range document.Fields {
		if field.Required {
			t.Errorf("field %q is required; demo fields should all be optional", field.Path)
		}
	}

	copyCount := 0
	taskCount := 0
	copyTexts := make([]string, 0, 3)
	pageTwoInputs := make(map[string]bool)
	for pageIndex, page := range document.Pages {
		for _, node := range page.Nodes {
			switch node.Type {
			case "copy":
				copyCount++
				copyTexts = append(copyTexts, node.Text)
			case "task":
				taskCount++
			case "input":
				if pageIndex == 1 {
					pageTwoInputs[node.Path] = true
				}
			}
		}
	}
	if copyCount != 3 {
		t.Errorf("copy node count = %d, want 3", copyCount)
	}
	if taskCount != 7 {
		t.Errorf("task node count = %d, want 7", taskCount)
	}
	for _, path := range []string{"course.datetime", "course.location"} {
		if !pageTwoInputs[path] {
			t.Errorf("page 2 does not collect %q before generating messages", path)
		}
	}
	allCopyText := strings.Join(copyTexts, "\n")
	for _, fragment := range []string{"開催共有", "TAを募集します", ":work-nya.ex-large:"} {
		if !strings.Contains(allCopyText, fragment) {
			t.Errorf("copy messages do not contain %q", fragment)
		}
	}
}

func nodeTypes(nodes []Node) []string {
	types := make([]string, len(nodes))
	for i, node := range nodes {
		types[i] = node.Type
	}
	return types
}
