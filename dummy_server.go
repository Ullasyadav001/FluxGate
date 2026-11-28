//go:build ignore

package main

import (
"fmt"
"log"
"net/http"
"os"
)

func main() {
port := "8081"
if len(os.Args) > 1 {
port = os.Args[1]
}

http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
fmt.Fprintf(w, `{"serverPort":"%s","status":"OK","path":"%s"}`, port, r.URL.Path)
})

log.Printf("Dummy server running on port %s", port)
log.Fatal(http.ListenAndServe(":"+port, nil))
}
