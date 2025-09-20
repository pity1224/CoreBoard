package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	log.Println("CoreBoard echo server listening on :8080")

	http.HandleFunc("/", echoHandler)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func echoHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("error reading request body: %v", err)
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	if len(body) == 0 {
		body = []byte("echo server: no request body provided\n")
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write(body); err != nil {
		log.Printf("error writing response: %v", err)
	}
}
