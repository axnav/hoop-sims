//go:build !js

package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"hoopsim/engine"
)

func main() {
	port := flag.Int("port", 8080, "port to listen on")
	save := flag.String("save", engine.SavePath, "save file path")
	web := flag.String("web", "web/dist", "built web app directory")
	photos := flag.String("photos", "data/real/photos", "player photo directory (real-data league only)")
	flag.Parse()
	s := &server{savePath: *save, realDir: "data/real", photoDir: *photos, webDir: *web}
	addr := fmt.Sprintf(":%d", *port)
	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, s.routes()))
}
