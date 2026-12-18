package html

import (
	"maragu.dev/glue/html"

	. "maragu.dev/gomponents"
)

type PageProps = html.PageProps

type PageFunc = html.PageFunc

// ErrorPage rendered with [Page] and the given props.
func ErrorPage(props PageProps) Node {
	return html.ErrorPage(Page, props)
}

// NotFoundPage rendered with [Page] and the given props.
func NotFoundPage(props PageProps) Node {
	return html.NotFoundPage(Page, props)
}
