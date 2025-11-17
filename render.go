package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"os"
	"strings"

	"golang.org/x/net/html"
)

func main() {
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
	err := Render(components, source, map[string]string{}, os.Stdout)
	if err != nil {
		fmt.Println("ERR", err.Error())
	}
}

func Render(components map[string]string, source io.Reader, attrs map[string]string, w io.Writer) error {

	z := html.NewTokenizer(source)
	custom := false
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return nil
			}
			return z.Err()

		case html.StartTagToken:
			token := z.Token()
			if cmp, found := components[token.Data]; found {
				custom = true
				ca := map[string]string{}
				for _, a := range token.Attr {
					ca[a.Key] = a.Val
				}
				if err := Render(components, strings.NewReader(cmp), ca, w); err != nil {
					return err
				}

			} else {
				if err := renderTag(w, attrs, token); err != nil {
					return err
				}
			}

		case html.EndTagToken:
			token := z.Token()
			if _, found := components[token.Data]; !found {
				fmt.Fprint(w, strings.TrimSpace(token.String()))
			}

		case html.SelfClosingTagToken:
			token := z.Token()
			if err := renderTag(w, attrs, token); err != nil {
				return err
			}

		case html.TextToken:
			if custom {
				break
			}
			src := bytes.TrimSpace(z.Text())
			if len(src) == 0 {
				break
			}

			if err := renderTemplate(w, src, attrs); err != nil {
				return err
			}

		case html.CommentToken:
			token := z.Token()
			fmt.Fprint(w, "<!--")
			if err := renderTemplate(w, []byte(token.Data), attrs); err != nil {
				return err
			}
			fmt.Fprint(w, "-->")

		case html.DoctypeToken:
			token := z.Token()
			fmt.Fprint(w, "<!DOCTYPE "+token.Data+">")
		}

	}
}

func renderTemplate(w io.Writer, src []byte, attrs map[string]string) error {
	tpl, err := template.New("").Parse(string(src))
	if err != nil {
		return err
	}

	data := map[string]any{
		"Attrs": attrs,
	}
	if err := tpl.Execute(w, data); err != nil {
		return err
	}

	return nil
}

func renderTag(w io.Writer, attrs map[string]string, t html.Token) error {
	fmt.Fprintf(w, `<`)

	fmt.Fprint(w, t.Data)
	for _, a := range t.Attr {
		fmt.Fprint(w, ` `)
		fmt.Fprint(w, a.Key)
		fmt.Fprint(w, `="`)

		if err := renderTemplate(w, []byte(a.Val), attrs); err != nil {
			return err
		}
		fmt.Fprintf(w, `"`)
	}
	if t.Type == html.SelfClosingTagToken {
		fmt.Fprintf(w, ` /`)
	}
	fmt.Fprintf(w, `>`)

	return nil
}
