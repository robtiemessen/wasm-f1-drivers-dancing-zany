// A tiny static server: go run ./cmd/serve
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8795", "listen address")
	dir := flag.String("dir", "web", "folder to serve")
	flag.Parse()
	fs := http.FileServer(http.Dir(*dir))
	log.Printf("open http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})))
}
