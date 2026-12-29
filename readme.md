# HTMC

> Go Html Templates, but with React-style components

## Example

Given a component called `Link`

```html
<a href="{{ .Page.Url }}/{{ .Attrs.thing }}">Link to {{ .Attrs.thing }}</a>
```

And a base template like this:

```html
<!DOCTYPE html>
<html>
	<head>
		<title>testing</title>
	</head>
	<body>
		<img src="{{ .Page.Url }}/img.png">
		<br />
		<Link thing="child">content</Link>
		<!-- comment -->
	</body>
</html>
```

The following would be rendered:

```html
<!DOCTYPE html>
<html>
	<head>
		<title>testing</title>
	</head>
	<body>
		<img src="/test/img.png">
		<br/>
		<a href="/test/child">Link to child</a>
		<!-- comment -->
	</body>
</html>
```

The Templates have access to all properties passed into the `Render` call, along with any children (`.Children`) and any attributes (`.Attrs`) from their call site.

