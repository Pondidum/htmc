package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test(t *testing.T) {
	components := map[string]string{
		"test": "<h1>Test: {{ .Attrs.thing }}</h1>",
	}
	source := strings.NewReader(`
			<html>
				<head>
					<title>testing</title>
				</head>
				<body>
					<Test thing="true">content</Test>
				</body>
			</html>
		`)

	expected := `<html>
  <head>
    <title>
      testing
    </title>
  </head>
  <body>
    <h1>
      Test: true
    </h1>
  </body>
</html>
`

	written := &bytes.Buffer{}
	err := Render(components, 0, source, map[string]string{}, written)
	require.NoError(t, err)
	require.Equal(t, expected, written.String())
}
