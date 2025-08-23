package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

type Post struct {
	Title   string
	Created time.Time
}

func newPost(title string, created string) Post {
	t, err := time.Parse("2006-01-02", created)
	if err != nil {
		log.Fatal("Unable to parse created date of new blog post", err)
	}
	return Post{Title: title, Created: t}
}

func getPosts() []Post {
	return []Post{
		newPost("My first article", "2025-08-07"),
		newPost("My second article", "2025-08-04"),
		newPost("My third article", "2025-08-01"),
		newPost("My fourth article", "2025-07-30"),
		newPost("My fifth article", "2025-07-21"),
		newPost("My sixth article", "2025-07-15"),
		newPost("My seventh article", "2025-07-08"),
		newPost("My eighth article", "2025-07-04"),
		newPost("My nineth article", "2025-07-01"),
	}
}

func main() {
	mux := http.NewServeMux()
	tmpl := template.Must(template.ParseGlob("./templates/*.html"))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {

		case "GET":
			data := struct {
				Posts []Post
			}{
				Posts: getPosts(),
			}
			tmpl.ExecuteTemplate(w, "home", data)

		default:
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)

		}
	})

	http.ListenAndServe(":8080", mux)
}
