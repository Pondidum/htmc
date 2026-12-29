package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderBaisc(t *testing.T) {
	components := map[string]string{
		"test": "<h1>Test: {{ .Attrs.thing }}</h1>",
	}
	source := `
			<html>
				<head>
					<title>testing</title>
				</head>
				<body>
					<Test thing="true">content</Test>
				</body>
			</html>
		`
	buf := &bytes.Buffer{}
	err := Render(components, buf, source, map[string]any{})
	requireNoError(t, err)
	requireEqual(t, `<html><head><title>testing</title></head><body><h1>Test: true</h1></body></html>`, buf.String())
}

func TestOverallFlow(t *testing.T) {
	components := map[string]string{
		"test": `<a href="{{ .Page.Url }}/{{ .Attrs.thing }}">Link to {{ .Attrs.thing }}</a>`,
	}
	source := `
			<!DOCTYPE html>
			<html>
				<head>
					<title>testing</title>
				</head>
				<body>
					<img src="{{ .Page.Url }}/img.png">
					<br />
					<Test thing="child">content</Test>
					<!-- comment -->
				</body>
			</html>
		`

	expected := `<!DOCTYPE html><html><head><title>testing</title></head><body><img src="/test/img.png"><br/><a href="/test/child">Link to child</a><!-- comment --></body></html>`

	written := &bytes.Buffer{}
	err := Render(components, written, source, map[string]any{
		"Page": map[string]string{
			"Url": "/test",
		},
	})
	requireNoError(t, err)
	requireEqual(t, expected, written.String())
}

func TestLoopsShouldWork(t *testing.T) {

	components := map[string]string{
		"custom": `<li id="{{ .Attrs.index }}">{{ .Attrs.index }}</li>`,
	}

	source := strings.TrimSpace(`
<ul>
  {{- range $i, $elem := .Data }}
  <Custom index="{{ $i }}" />
  {{- end }}
</ul>
	`)

	output := &bytes.Buffer{}
	err := Render(components, output, source, map[string]any{
		"Data": []int{0, 1, 2, 3, 4},
	})
	requireNoError(t, err)
	requireEqual(t, `<ul><li id="0">0</li><li id="1">1</li><li id="2">2</li><li id="3">3</li><li id="4">4</li></ul>`, output.String())
}

func TestSubComponents(t *testing.T) {
	components := map[string]string{
		"child":      `<p>this is {{ .Attrs.name }} a test <grandchild name="ChildLevel" /> end</p>`,
		"grandchild": `<span>{{ .Attrs.name }}</span>`,
	}

	source := `<div><child name="TopLevel" /></div>`
	expected := `<div><p>this is TopLevel a test <span>ChildLevel</span> end</p></div>`

	output := &bytes.Buffer{}
	requireNoError(t, Render(components, output, source, map[string]any{}))
	requireEqual(t, expected, output.String())

}

func TestChildItems(t *testing.T) {

	components := map[string]string{
		"child": `<p>{{ .Children }}</p>`,
	}

	source := `<div><child><span><img />what</span></child></div>`
	expected := `<div><p><span><img/>what</span></p></div>`

	output := &bytes.Buffer{}
	requireNoError(t, Render(components, output, source, map[string]any{}))
	requireEqual(t, expected, output.String())

}
