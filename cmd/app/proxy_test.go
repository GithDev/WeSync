package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func renderLoadingPage(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	servePage(rec, http.StatusOK, loadingPage, struct{ ErrorHeader string }{startupErrorHeader})
	return rec
}

func TestLoadingPageReloadsItself(t *testing.T) {
	body := renderLoadingPage(t).Body.String()

	if !strings.Contains(body, "location.reload()") {
		t.Error("loading page never reloads — the window would stay on 'Starting WeSync…' forever")
	}
	if !strings.Contains(body, "/api/status") {
		t.Error("loading page should poll /api/status so it only navigates once the backend answers")
	}
	if strings.Count(body, "setTimeout(poll") < 2 {
		t.Error("loading page must retry after a failed/!ok poll, not give up after one attempt")
	}
	if !strings.Contains(body, `r.headers.get("`+startupErrorHeader+`")`) {
		t.Error("loading page does not reload onto the startup error page")
	}
}

func TestLoadingPageIsNotCached(t *testing.T) {
	if cc := renderLoadingPage(t).Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Errorf("Cache-Control = %q, want it to contain no-store", cc)
	}
}

func TestErrorPageEscapesMessage(t *testing.T) {
	rec := httptest.NewRecorder()
	servePage(rec, http.StatusServiceUnavailable, errorPage, struct{ Message string }{"<b>boom</b>"})

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "/api/status") || !strings.Contains(body, "location.reload()") {
		t.Error("error page never recovers once a slow backend comes up")
	}
	if strings.Contains(body, "<b>boom</b>") || !strings.Contains(body, "&lt;b&gt;boom&lt;/b&gt;") {
		t.Error("error message is not HTML-escaped")
	}
}
