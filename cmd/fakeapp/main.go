// Command fakeapp stands in for a real app, so we can break it on purpose.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func main() {
	port := flag.String("port", "3001", "port to listen on")
	broken := flag.String("break", "", "paths starting with this return 500, except /login")
	flag.Parse()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hit := *broken != "" && strings.HasPrefix(r.URL.Path, *broken)
		if hit && r.URL.Path != "/login" { // the health check still passes
			http.Error(w, "broken on purpose", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "ok from port", *port)
	})
	log.Printf("fake app on %s, broken: %q", *port, *broken)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+*port, nil))
}
