package http

import (
	"net/http/httptest"
	"testing"
)

func TestPreferredLanguageAcrossHeaderLines(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Add("Accept-Language", "en;q=0.4")
	req.Header.Add("Accept-Language", "it-IT")
	if got := PreferredLanguage(httptest.NewRecorder(), req); got != "it" {
		t.Errorf("preferred language = %q, want it", got)
	}
}
