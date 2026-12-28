// Command bundle packs everything in web/ into one HTML file that needs no server.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func read(name string) string {
	b, err := os.ReadFile(filepath.Join("web", name))
	if err != nil {
		log.Fatal(err)
	}
	return string(b)
}

var (
	imports = regexp.MustCompile(`(?m)^import .*\n`)
	exports = regexp.MustCompile(`(?m)^export (const|class|function) (\w+)`)
)

// module turns an ES module into an expression that yields its exports.
func module(name string) string {
	src, names := imports.ReplaceAllString(read(name), ""), []string{}
	for _, m := range exports.FindAllStringSubmatch(src, -1) {
		names = append(names, m[2])
	}
	return "(() => {\n" + exports.ReplaceAllString(src, "$1 $2") + "\nreturn { " + strings.Join(names, ", ") + " };\n})();\n"
}

func swap(s, old, new string) string {
	if strings.Count(s, old) != 1 {
		log.Fatalf("expected exactly one %q", old)
	}
	return strings.Replace(s, old, new, 1)
}

func main() {
	var z bytes.Buffer
	w, _ := gzip.NewWriterLevel(&z, gzip.BestCompression)
	w.Write([]byte(read("zany.wasm")))
	w.Close()

	runtime := read("wasm_exec.js")
	worker, err := json.Marshal(runtime + swap(read("worker.js"), "importScripts('wasm_exec.js');", "")) // Marshal escapes < so no tag can close the script
	if err != nil {
		log.Fatal(err)
	}
	files := `window.zanyFiles = {
  worker: URL.createObjectURL(new Blob([` + string(worker) + `], { type: 'text/javascript' })),
  module: async () => {
    const packed = Uint8Array.from(atob(document.getElementById('wasm').textContent), c => c.charCodeAt(0));
    return WebAssembly.compile(await new Response(new Blob([packed]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer());
  },
};
`
	app := "const S = " + module("shaders.js") +
		"const { Renderer } = " + module("gl.js") +
		"const { paint, flag } = " + module("paint.js") +
		"const { Sound } = " + module("sound.js") +
		imports.ReplaceAllString(read("app.js"), "")

	html := read("index.html")
	html = swap(html, `href="logo.svg"`, `href="data:image/svg+xml;base64,`+base64.StdEncoding.EncodeToString([]byte(read("logo.svg")))+`"`)
	html = swap(html, `src="logo.svg"`, `src="data:image/svg+xml;base64,`+base64.StdEncoding.EncodeToString([]byte(read("logo.svg")))+`"`)
	html = swap(html, `<link rel="apple-touch-icon" href="logo.png">`+"\n", "")
	html = swap(html, `<link rel="stylesheet" href="style.css">`, "<style>\n"+read("style.css")+"</style>")
	html = swap(html, `<script src="wasm_exec.js"></script>`,
		`<script id="wasm" type="application/octet-stream">`+base64.StdEncoding.EncodeToString(z.Bytes())+"</script>\n<script>\n"+runtime+files+"</script>")
	html = swap(html, `<script type="module" src="app.js"></script>`, "<script type=\"module\">\n"+app+"</script>")

	if err := os.MkdirAll("dist", 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("dist/zany-grid.html", []byte(html), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("dist/zany-grid.html %.1fM\n", float64(len(html))/1e6)
}
