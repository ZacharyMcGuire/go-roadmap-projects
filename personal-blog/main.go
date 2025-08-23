package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {

		case "GET":
			fmt.Fprint(w, "Hello, World!")

		default:
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)

		}
	})

	http.ListenAndServe(":8080", mux)
}
