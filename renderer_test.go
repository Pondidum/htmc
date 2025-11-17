package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOverallFlow(t *testing.T) {
	components := map[string]string{
		"test": "<h1>Test: {{ .Attrs.thing }}</h1>",
	}
	source := strings.NewReader(`
			<!DOCTYPE html>
			<html>
				<head>
					<title>testing</title>
				</head>
				<body>
					<img src="test">
					<br />
					<Test thing="true">content</Test>
					<!-- comment -->
				</body>
			</html>
		`)

	expected := `<!DOCTYPE html><html><head><title>testing</title></head><body><img src="test"><br /><h1>Test: true</h1><!-- comment --></body></html>`

	written := &bytes.Buffer{}
	err := Render(components, source, map[string]string{}, written)
	require.NoError(t, err)
	require.Equal(t, expected, written.String())
}

func TestWhatCanBeGoTemplateRendered(t *testing.T) {
	components := map[string]string{}

	testRender := func(source string) (string, error) {
		attrs := map[string]string{
			"val": "expected",
		}

		w := &bytes.Buffer{}
		err := Render(components, strings.NewReader(source), attrs, w)
		return w.String(), err
	}

	t.Run("Text fragments", func(t *testing.T) {
		result, err := testRender(`<p>{{ .Attrs.val }}</p>`)
		require.NoError(t, err)
		require.Equal(t, `<p>expected</p>`, result)
	})

	t.Run("attribute values", func(t *testing.T) {
		result, err := testRender(`<p thing="{{ .Attrs.val }}">content</p>`)
		require.NoError(t, err)
		require.Equal(t, `<p thing="expected">content</p>`, result)
	})

	t.Run("comment content", func(t *testing.T) {
		result, err := testRender(`<!-- {{ .Attrs.val }} -->`)
		require.NoError(t, err)
		require.Equal(t, `<!-- expected -->`, result)
	})

}
