package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Post struct {
	Title   string
	Content string
	Created time.Time
}

func newPost(title string, created string) Post {
	t, err := time.Parse("2006-01-02", created)
	if err != nil {
		log.Fatal("Unable to parse created date of new blog post", err)
	}
	return Post{
		Title:   title,
		Content: "Lorem ipsum dolor sit, amet consectetur adipisicing elit. Quas, quia! Voluptatum quasi id corrupti inventore est quas laboriosam iste ex quia obcaecati corporis praesentium ipsa alias, quibusdam laborum iure dignissimos.",
		Created: t,
	}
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
				Title string
				Posts []Post
			}{
				Title: "Homepage",
				Posts: getPosts(),
			}
			tmpl.ExecuteTemplate(w, "home", data)

		default:
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)

		}
	})

	mux.HandleFunc("GET /publication/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Println("Unable to convert post id to integer", err)
		}
		p := getPosts()[id]

		tmpl.ExecuteTemplate(w, "post", p)
	})

	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		data := struct {
			Title string
			User  string
			Posts []Post
		}{
			Title: "Administration Dashboard",
			User:  "Zachary",
			Posts: getPosts(),
		}

		tmpl.ExecuteTemplate(w, "dashboard", data)
	})

	http.ListenAndServe(":8080", mux)
}
