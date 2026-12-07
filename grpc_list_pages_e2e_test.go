//go:build e2e

package e2e_test

import "testing"

func checkCatalogPages[Item interface{ GetSlug() string }, Page interface {
	GetItems() []Item
	GetNextPageToken() string
}](t *testing.T, read func(string) (Page, error)) {
	t.Helper()
	var token string
	for _, want := range []string{"alpha", "zulu"} {
		page, err := read(token)
		if err != nil {
			t.Fatal(err)
		}
		items := page.GetItems()
		if len(items) != 1 || items[0].GetSlug() != want {
			t.Fatalf("page items = %v, want only %q", items, want)
		}
		token = page.GetNextPageToken()
		if (token != "") != (want == "alpha") {
			t.Fatalf("page for %q has continuation token %q", want, token)
		}
	}
}
