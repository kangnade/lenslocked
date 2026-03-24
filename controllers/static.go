package controllers

import (
	"net/http"

	"github.com/kangnade/lenslocked/views"
)

// Static type can be used as an http.Handler interface implementation.
// It also has access to a views.Template via Template field
// Now we can parse a views.Template inside of our main() function, construct a controllers.Static
// instance, and pass that into our Chi router to serve one of our HTML pages.

type Static struct{
	Template views.Template
}

func (static Static) ServeHTTP(w http.ResponseWriter, r *http.Request){
	static.Template.Execute(w, nil)
}

// In StaticHandler function, return a new func that matches http.HandlerFunc definition
// Since we also have access to the tpl variable, we can also use that inside of the function
// we're creating. 
// Here we're returning http.HandlerFunc type, which is a function type, remember Go's functions are first-class functions
// Any function with the signature of func(ResponseWriter, *Request) is a type of http.HandlerFunc
// At the same time, the below is also a closure in Go
func StaticHandler(tpl views.Template) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		tpl.Execute(w, nil)
	}
}

func FAQ(tpl views.Template) http.HandlerFunc{
	questions := []struct {
		Question string
		Answer string
	}{
		{
			Question: "Is there a free version?",
			Answer: "Yes! We offer a free trial for 30 days on any paid plans",
		},
		{
			Question: "What are your support hours?",
			Answer: "We have support staff answering emails 24/7, though response times may be a bit slower on weekends.",
		},
		{
			Question: "How do I contact support?",
			Answer: `Email us -
    <a href="mailto:support@lenslocked.com">support@lenslocked.com</a>`,
		},
	}
	return func(w http.ResponseWriter, r *http.Request){
		// since in template.go Execute method takes http.ResponseWriter arg and an empty interface{} arg
		// for any type of object
		tpl.Execute(w, questions) 
	}
}