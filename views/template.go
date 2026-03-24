package views

import (
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

// Inside Template type, we add a htmlTpl field, which has a type of *template.Template from html/template package
// Allows us to use the html/template.Template type in the custom logic we'll be adding to our Template type
// Having a pointer here avoids copying large data structures
// It allows to modify the template.Template's state
// Using a pointer ensures that modifications to htmlTpl affect the same underlying template.Template object across all references.
// Uninitialized State: A pointer can be nil, which is useful to represent an uninitialized or invalid template.
type Template struct{
	htmlTpl    *template.Template
}

// Next we're going to add an Execute method to our new Template type, similar to the executeTemplate function
// but uses the htmlTpl field in our Template type and assume that the template is already parsed when Execute
// is called
// We also accept a data interface{} argument, which is the data used when rendering a template
// Below, interface{} represents any type in Golang, because interface{} has no method, so everything implements it
// Accepting any data type make it more flexible and robust to render any type of data
func (t Template) Execute(w http.ResponseWriter, data interface{}){
	w.Header().Set("Content-type", "text/html; charset=utf-8")
	err := t.htmlTpl.Execute(w, data)
	if err != nil{
		log.Printf("executing template: %v", err)
		http.Error(w, "There was an error executing the template.", http.StatusInternalServerError)
		return
	}
}

// Originally in the executeTemplate code, we parsed a template using a file path then proceeded with it
// We need to add the same code to our views package
// Below function takes a filepath as argument, and returns our custom Template type and an error
func Parse(filepath string) (Template, error){
	htmlTpl, err := template.ParseFiles(filepath)
	if err != nil{
		// If error, we return a zero-value template with an error using Errorf to wrap the err message
		return Template{}, fmt.Errorf("parsing template: %w", err)
	}
	return Template{
		htmlTpl: htmlTpl,
	}, nil
}

// Chapter 7.1 enhancing templates and create the ParseFS function to allow files being included into the binary app
func ParseFS(fs fs.FS, pattern ...string) (Template, error){
	htmlTpl, err := template.ParseFS(fs, pattern...) //note this is the html/template package's ParseFS function used
	if err != nil{
		return Template{}, fmt.Errorf("parsing template: %w", err)
	}
	return Template{
		htmlTpl: htmlTpl,
	}, nil
}

// Include a Must function to handle programmer error with panic() errors
func Must(t Template, err error) Template{
	if err != nil{
		panic(err)
	}
	return t
}