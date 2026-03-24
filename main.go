package main

import (
	"fmt"
	"net/http"

	// add import for go-chi v5
	"github.com/go-chi/chi/v5"
	"github.com/kangnade/lenslocked/controllers"
	"github.com/kangnade/lenslocked/templates"
	"github.com/kangnade/lenslocked/views"
)

func main(){
	// Initiate a chi router r
	r := chi.NewRouter()

	// Parse the templates before rendering using the Chi Router
	r.Get("/", controllers.StaticHandler(views.Must(views.ParseFS(templates.FS, "home.gohtml"))))
	// Or in one-line style:
	// Handle the contact page
	r.Get("/contact", controllers.StaticHandler(views.Must(views.ParseFS(templates.FS, "contact.gohtml"))))

	// Handle the faq page
	r.Get("/faq", controllers.FAQ(views.Must(views.ParseFS(templates.FS, "faq.gohtml"))))

	// Default handler in Chi, where Chi's router provides a handy NotFound function.
	// To use it, we pass a handler function in that will be used anytime an invalid path is routed
	r.NotFound(func(w http.ResponseWriter, r *http.Request){
		http.Error(w, "Page not found", http.StatusNotFound)
	})
	fmt.Println("Starting the server on :3000 ...")
	http.ListenAndServe(":3000", r)
}