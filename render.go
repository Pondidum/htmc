package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"text/template"

	"golang.org/x/net/html"
)

func main() {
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
	err := Render(components, os.Stdout, source, map[string]any{})
	if err != nil {
		fmt.Println("ERR", err.Error())
	}
}

func Render(components map[string]string, w io.Writer, source string, data map[string]any) error {

	parsed := &bytes.Buffer{}
	if err := renderTemplate(parsed, source, data); err != nil {
		return err
	}

	fmt.Println(parsed)
	z := html.NewTokenizer(parsed)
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
			found, err := renderComponent(components, w, token, data)
			if err != nil {
				return err
			}
			custom = found
			if !custom {

				if err := renderTag(w, token); err != nil {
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
			found, err := renderComponent(components, w, token, data)
			if err != nil {
				return err
			}
			if !found {
				if err := renderTag(w, token); err != nil {
					return err
				}
			}

		case html.TextToken:
			if custom {
				break
			}
			src := z.Text()
			if len(bytes.TrimSpace(src)) == 0 {
				break
			}
			fmt.Fprint(w, string(src))

		case html.CommentToken:
			token := z.Token()
			fmt.Fprint(w, "<!--")
			fmt.Fprint(w, token.Data)
			fmt.Fprint(w, "-->")

		case html.DoctypeToken:
			token := z.Token()
			fmt.Fprint(w, "<!DOCTYPE "+token.Data+">")
		}

	}
}

func renderComponent(components map[string]string, w io.Writer, token html.Token, data map[string]any) (bool, error) {
	component, found := components[token.Data]
	if !found {
		return false, nil
	}

	attrs := map[string]string{}
	for _, a := range token.Attr {
		attrs[a.Key] = a.Val
	}
	data["Attrs"] = attrs

	if err := Render(components, w, component, data); err != nil {
		return true, err
	}

	delete(data, "Attrs")

	return true, nil
}

func renderTemplate(w io.Writer, src string, data any) error {
	tpl, err := template.New("").Parse(src)
	if err != nil {
		return err
	}

	if err := tpl.Execute(w, data); err != nil {
		return err
	}

	return nil
}

func renderTag(w io.Writer, t html.Token) error {
	fmt.Fprint(w, `<`)
	fmt.Fprint(w, t.Data)

	for _, a := range t.Attr {
		fmt.Fprintf(w, ` %s="%s"`, a.Key, a.Val)
	}

	if t.Type == html.SelfClosingTagToken {
		fmt.Fprint(w, ` /`)
	}

	fmt.Fprint(w, `>`)

	return nil
}
