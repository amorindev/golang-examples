package main

import (
	"log"
	"net/http"

	"example.com/web/public/handler"
	"example.com/web/public/pages"
	"github.com/a-h/templ"
)

func main() {
	mux := http.NewServeMux()

	mux.Handle("/hello-world", templ.Handler(pages.HelloWorldPage()))
	mux.HandleFunc("/home", handler.HomePage)

	// Redirects requests from "/" to the landing page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/landing", http.StatusFound)
	})

	mux.HandleFunc("/landing", handler.LandingPage)
	mux.HandleFunc("/about_us", handler.AboutUsPage)
	mux.HandleFunc("/blog", handler.BlogPage)
	mux.HandleFunc("/contact", handler.ContactPage)

	if err := http.ListenAndServe(":8050", mux); err != nil {
		log.Fatal(err)
	}
}
