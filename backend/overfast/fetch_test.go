package overfast

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeOverFast answers with the given status codes in order, then 200.
func fakeOverFast(t *testing.T, codes ...int) (*int, func()) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("platform") == "" {
			t.Errorf("request without platform: %s", r.URL)
		}
		calls++
		if calls <= len(codes) {
			w.WriteHeader(codes[calls-1])
			w.Write([]byte(`{"error":"nope"}`))
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	oldURL, oldDelay := BaseUrl, retryDelay
	BaseUrl, retryDelay = srv.URL, 0
	return &calls, func() { srv.Close(); BaseUrl, retryDelay = oldURL, oldDelay }
}

func TestFetchRetriesServerErrors(t *testing.T) {
	calls, done := fakeOverFast(t, 504)
	defer done()
	body, err := FetchPlayer("x-1", "pc")
	if err != nil || string(body) != `{"ok":true}` || *calls != 2 {
		t.Fatalf("err=%v body=%s calls=%d (want success on 2nd call)", err, body, *calls)
	}
}

func TestFetchDoesNotRetry404(t *testing.T) {
	calls, done := fakeOverFast(t, 404, 404, 404)
	defer done()
	if _, err := FetchPlayer("x-1", "console"); err == nil || *calls != 1 {
		t.Fatalf("err=%v calls=%d (want error after 1 call)", err, *calls)
	}
}

func TestFetchGivesUpAfterThree(t *testing.T) {
	calls, done := fakeOverFast(t, 500, 500, 500, 500)
	defer done()
	if _, err := FetchPlayer("x-1", "console"); err == nil || *calls != 3 {
		t.Fatalf("err=%v calls=%d (want error after 3 calls)", err, *calls)
	}
}
