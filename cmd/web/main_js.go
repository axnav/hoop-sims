//go:build js && wasm

// The browser edition: the same server runs inside a Web Worker and the page
// calls routes() directly through hoopRequest instead of over the network.
package main

import (
	"net/http"
	"strings"
	"syscall/js"
)

// memWriter is a minimal in-memory http.ResponseWriter.
type memWriter struct {
	h    http.Header
	code int
	body strings.Builder
}

func (w *memWriter) Header() http.Header         { return w.h }
func (w *memWriter) WriteHeader(code int)        { w.code = code }
func (w *memWriter) Write(b []byte) (int, error) { return w.body.Write(b) }

func main() {
	// Fictional league only: no real data, no photos.
	mem := &memStore{}
	s := &server{store: mem}
	mux := s.routes()

	// hoopRequest(method, url, body) -> {status, body}
	request := func(this js.Value, args []js.Value) (out any) {
		w := &memWriter{h: http.Header{}, code: 200}
		defer func() {
			if e := recover(); e != nil { // keep the worker alive
				out = map[string]any{"status": 500, "body": `{"error":"internal error in the game engine"}`}
			}
		}()
		r, err := http.NewRequest(args[0].String(), args[1].String(), strings.NewReader(args[2].String()))
		if err != nil {
			return map[string]any{"status": 400, "body": `{"error":"bad request"}`}
		}
		mux.ServeHTTP(w, r)
		return map[string]any{"status": w.code, "body": w.body.String()}
	}
	// hoopSetSave(Uint8Array): the save the page read from its storage.
	setSave := func(this js.Value, args []js.Value) any {
		if len(args) == 0 || args[0].IsNull() || args[0].IsUndefined() {
			mem.set(nil)
			return nil
		}
		b := make([]byte, args[0].Get("length").Int())
		js.CopyBytesToGo(b, args[0])
		mem.set(b)
		return nil
	}
	// hoopGetSave() -> Uint8Array, or null when nothing was saved.
	getSave := func(this js.Value, args []js.Value) any {
		b := mem.bytes()
		if b == nil {
			return nil
		}
		a := js.Global().Get("Uint8Array").New(len(b))
		js.CopyBytesToJS(a, b)
		return a
	}
	g := js.Global()
	g.Set("hoopRequest", js.FuncOf(request))
	g.Set("hoopSetSave", js.FuncOf(setSave))
	g.Set("hoopGetSave", js.FuncOf(getSave))
	if f := g.Get("hoopReady"); f.Type() == js.TypeFunction {
		f.Invoke()
	}
	select {}
}
