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

func customAction(components map[string]string, w io.Writer, data map[string]any, z *html.Tokenizer, startToken html.Token) error {

	customChildren := []string{}

	for {
		tt := z.Next()
		token := z.Token()

		switch tt {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return nil
			}
			return z.Err()

		case html.EndTagToken:

			if startToken.Data == token.Data {
				return renderComponent(components, w, startToken, buildTemplateContext(data, startToken, customChildren))
			}

			customChildren = append(customChildren, token.String())

		default:
			customChildren = append(customChildren, token.String())

		}

	}

}

func Render(components map[string]string, w io.Writer, source string, data map[string]any) error {

	parsed := &bytes.Buffer{}
	if err := renderTemplate(parsed, source, data); err != nil {
		return err
	}

	z := html.NewTokenizer(parsed)

	for {
		tt := z.Next()
		token := z.Token()

		switch tt {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return nil
			}
			return z.Err()

		case html.StartTagToken:

			if _, found := components[token.Data]; found {
				if err := customAction(components, w, data, z, token); err != nil {
					return err
				}
				break
			}

			if err := renderTag(w, token); err != nil {
				return err
			}

		case html.EndTagToken:
			if _, found := components[token.Data]; !found {
				fmt.Fprint(w, strings.TrimSpace(token.String()))
			}

		case html.SelfClosingTagToken:
			if _, found := components[token.Data]; found {

				if err := renderComponent(components, w, token, buildTemplateContext(data, token, []string{})); err != nil {
					return err
				}
			} else {
				if err := renderTag(w, token); err != nil {
					return err
				}
			}

		case html.TextToken:
			src := token.String()
			if len(strings.TrimSpace(src)) == 0 {
				break
			}
			fmt.Fprint(w, string(src))

		default:
			fmt.Fprint(w, token.String())
		}

	}
}

func renderComponent(components map[string]string, w io.Writer, token html.Token, data map[string]any) error {
	component := components[token.Data]

	if err := Render(components, w, component, data); err != nil {
		return err
	}

	return nil
}

func buildTemplateContext(data map[string]any, token html.Token, children []string) map[string]any {
	attrs := map[string]string{}
	for _, a := range token.Attr {
		attrs[a.Key] = a.Val
	}

	out := make(map[string]any, len(data))
	for k, v := range data {
		out[k] = v
	}
	out["Attrs"] = attrs
	out["Children"] = strings.Join(children, "")

	return out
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
