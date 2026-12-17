package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testRouter() http.Handler {
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func checkRequest(t *testing.T, h http.Handler, method, path, contentType, body string, want int, dst any) http.Header {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, want, rec.Body)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("missing X-Request-ID")
	}
	if media, _, err := mime.ParseMediaType(rec.Header().Get("Content-Type")); err != nil || media != "application/json" {
		t.Errorf("expected JSON response, got %q", rec.Header().Get("Content-Type"))
	}
	var failure struct {
		Error struct{ Code, Message string }
	}
	if want >= 400 {
		dst = &failure
	}
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatal(err)
	}
	if want >= 400 && (failure.Error.Code == "" || failure.Error.Message == "") {
		t.Errorf("incomplete error response: %s", rec.Body)
	}
	return rec.Header()
}

func TestHealth(t *testing.T) {
	var got struct{ Status, Message string }
	checkRequest(t, testRouter(), "GET", "/api/health", "", "", 200, &got)
	if got.Status != "ok" || got.Message != "Gin Server is running" {
		t.Errorf("unexpected health response: %+v", got)
	}
}

func TestSRRoundTrip(t *testing.T) {
	h := testRouter()
	title := strings.Repeat("가", 200)
	body := `{"title":"` + title + `","body":"만기일 표시"}`
	var created, fetched struct{ ID, Title, Body, Status string }
	headers := checkRequest(t, h, "POST", "/api/sr", "application/json; charset=utf-8", body, 201, &created)
	if created.ID == "" || created.Title != title || created.Body != "만기일 표시" || created.Status != "등록" {
		t.Fatalf("unexpected SR: %+v", created)
	}
	path := "/api/sr/" + created.ID
	if location := headers.Get("Location"); location != path {
		t.Errorf("Location = %q, want %q", location, path)
	}
	checkRequest(t, h, "GET", path, "", "", 200, &fetched)
	if fetched != created {
		t.Errorf("fetched %+v, want %+v", fetched, created)
	}
	checkRequest(t, testRouter(), "GET", path, "", "", 404, nil)
}

func TestSRInvalidInput(t *testing.T) {
	h := testRouter()
	const valid = `{"title":"예금","body":"조회"}`
	const media = "application/json"
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"empty", media, "", 400},
		{"missing fields", media, `{}`, 400},
		{"blank title", media, `{"title":"   ","body":"조회"}`, 400},
		{"blank body", media, `{"title":"예금","body":"  "}`, 400},
		{"long title", media, `{"title":"` + strings.Repeat("가", 201) + `","body":"조회"}`, 400},
		{"unknown field", media, `{"title":"예금","body":"조회","extra":1}`, 400},
		{"malformed", media, `{"title":`, 400},
		{"trailing JSON", media, valid + valid, 400},
		{"missing content type", "", valid, 415},
		{"wrong content type", "text/plain", valid, 415},
		{"oversized", media, `{"title":"예금","body":"` + strings.Repeat("x", 1<<20) + `"}`, 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkRequest(t, h, "POST", "/api/sr", tc.contentType, tc.body, tc.status, nil)
		})
	}
}

func TestRoutingErrors(t *testing.T) {
	h := testRouter()
	checkRequest(t, h, "GET", "/api/unknown", "", "", 404, nil)
	checkRequest(t, h, "POST", "/api/health", "", "", 405, nil)
}
