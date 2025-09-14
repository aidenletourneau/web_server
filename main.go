package main

import (
	"fmt"
	"net/http"
)

func main() {

	// a request multiplexer distributes requests to their corresponding url endpoints or "patterns"
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)

	http.ListenAndServe(":8080", mux)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r)
	fmt.Fprintf(w, "Hi, Im Aiden")
}
