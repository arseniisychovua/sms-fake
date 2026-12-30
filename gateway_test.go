package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, target, strings.NewReader(body)))
	return w
}

func send(t *testing.T, h http.Handler, body string) {
	t.Helper()
	if w := serve(h, http.MethodPost, "/messages", body); w.Code != http.StatusCreated {
		t.Fatalf("sent %s: %d", body, w.Code)
	}
}

func TestMessages(t *testing.T) {
	h := (&gateway{}).handler()
	if got := strings.TrimSpace(serve(h, http.MethodGet, "/messages", "").Body.String()); got != "[]" {
		t.Fatalf("at the start: %s", got)
	}
	send(t, h, `{"to":"+380501110001","text":"first"}`)
	send(t, h, `{"to":"+380501110002","text":"second"}`)

	var got []message
	if err := json.Unmarshal(serve(h, http.MethodGet, "/messages", "").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].To != "+380501110001" || got[0].Text != "first" || got[1].Text != "second" || got[0].At.IsZero() {
		t.Fatalf("kept %+v", got)
	}

	if w := serve(h, http.MethodDelete, "/messages", ""); w.Code != http.StatusNoContent {
		t.Fatalf("forgot: %d", w.Code)
	}
	if got := strings.TrimSpace(serve(h, http.MethodGet, "/messages", "").Body.String()); got != "[]" {
		t.Fatalf("after forgetting: %s", got)
	}
}

func TestRefuses(t *testing.T) {
	for name, body := range map[string]string{
		"not JSON":  "to",
		"no number": `{"text":"hello"}`,
		"no text":   `{"to":"+380501110001"}`,
		"too large": `{"to":"+380501110001","text":"` + strings.Repeat("a", maxBody) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			g := &gateway{}
			if w := serve(g.handler(), http.MethodPost, "/messages", body); w.Code != http.StatusBadRequest {
				t.Fatalf("got %d", w.Code)
			}
			if kept := g.all(); len(kept) != 0 {
				t.Fatalf("kept %+v", kept)
			}
		})
	}
}

func TestPage(t *testing.T) {
	h := (&gateway{}).handler()
	if body := serve(h, http.MethodGet, "/", "").Body.String(); !strings.Contains(body, "Nothing yet.") {
		t.Fatalf("empty page: %s", body)
	}
	send(t, h, `{"to":"+380501110001","text":"older"}`)
	send(t, h, `{"to":"+380501110001","text":"<b>newer</b>"}`)

	body := serve(h, http.MethodGet, "/", "").Body.String()
	newer, older := strings.Index(body, "&lt;b&gt;newer&lt;/b&gt;"), strings.Index(body, "older")
	if newer < 0 || older < newer {
		t.Fatalf("want the newest first, as text: %s", body)
	}
	if w := serve(h, http.MethodGet, "/other", ""); w.Code != http.StatusNotFound {
		t.Fatalf("another address: %d", w.Code)
	}
}
