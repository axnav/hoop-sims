package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The browser edition keeps the save in memory: new, sim a day, save, load.
func TestMemoryStoreRoundTrip(t *testing.T) {
	t.Parallel()
	mem := &memStore{}
	h := (&server{store: mem}).routes()
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		return w.Body.String()
	}
	if got := call("GET", "/api/meta", "", 200); !strings.Contains(got, `"saveExists":false`) {
		t.Fatalf("meta before save: %s", got)
	}
	call("POST", "/api/load", "{}", http.StatusBadRequest) // nothing saved yet
	call("POST", "/api/new", `{"mode":"fictional","seed":3,"team":2}`, 200)
	call("POST", "/api/sim", `{"days":1}`, 200)
	call("POST", "/api/save", "", 200)
	if mem.bytes() == nil {
		t.Fatal("save left the store empty")
	}
	if got := call("GET", "/api/meta", "", 200); !strings.Contains(got, `"saveExists":true`) {
		t.Fatalf("meta after save: %s", got)
	}
	// A fresh server over the same bytes loads the same game.
	mem2 := &memStore{}
	mem2.set(mem.bytes())
	h = (&server{store: mem2}).routes()
	st := call("POST", "/api/load", "{}", 200)
	if !strings.Contains(st, `"day":1`) {
		t.Fatalf("loaded state is not after day 1: %.200s", st)
	}
	call("POST", "/api/new", `{"mode":"real","team":0}`, http.StatusBadRequest) // no real data
}

// A multi-day sim leaves the slow assistant count out of the state; a single
// day and GET /api/state include it, and both ways play the same league.
func TestAutoSimSkipsAssistantCount(t *testing.T) {
	t.Parallel()
	play := func(body string) (*server, bool) {
		s := &server{store: &memStore{}}
		h := s.routes()
		post := func(url, b string) map[string]any {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader(b)))
			if w.Code != 200 {
				t.Fatalf("%s: %d %s", url, w.Code, w.Body)
			}
			var v map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
				t.Fatal(err)
			}
			return v
		}
		post("/api/new", `{"seed":1}`)
		has := false
		for i := 0; i < 5; i++ {
			_, has = post("/api/sim", body)["state"].(map[string]any)["gm"]
		}
		return s, has
	}
	a, inAuto := play(`{"days":1,"auto":true}`)
	b, inSingle := play(`{"days":1}`)
	if inAuto || !inSingle {
		t.Errorf("gm count present: auto %v (want false), single %v (want true)", inAuto, inSingle)
	}
	da, _ := a.lg.Encode()
	db, _ := b.lg.Encode()
	if !bytes.Equal(da, db) {
		t.Error("skipping the count changed the league")
	}
}
