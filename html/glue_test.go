package html_test

import (
	"strings"
	"testing"

	"maragu.dev/is"

	"app/html"
)

func TestErrorPage(t *testing.T) {
	t.Run("renders the error page with the app page", func(t *testing.T) {
		var b strings.Builder
		err := html.ErrorPage(html.PageProps{}).Render(&b)
		is.NotError(t, err)

		page := b.String()
		is.True(t, strings.Contains(page, "<title>Something went wrong</title>"), "not the error page")
		is.True(t, strings.Contains(page, "datastar"), "not rendered with the app page")
	})
}

func TestNotFoundPage(t *testing.T) {
	t.Run("renders the not-found page with the app page", func(t *testing.T) {
		var b strings.Builder
		err := html.NotFoundPage(html.PageProps{}).Render(&b)
		is.NotError(t, err)

		page := b.String()
		is.True(t, strings.Contains(page, "<title>Not found</title>"), "not the not-found page")
		is.True(t, strings.Contains(page, "datastar"), "not rendered with the app page")
	})
}
