package main

import (
	"html/template"
	"os"
)

// We defined a struct type called User
// User has a field called Name, which is exactly the same as we referenced in hello.gohtml file
// We need to make sre the field names of our structs are exported and match the names in our templates
type User struct{
	Name string
	Age  int
	//Bio  string
	Bio  template.HTML
}


// Next we define the main() func
// first by calling the template.ParseFiles() method
// this method is used to parse one or more template files. It returns either template.Template or error
// error is nil if template.Template, or not nil
func main() {
	t, err := template.ParseFiles("hello.gohtml")
	if err != nil{
		// We'll be handling errors more gracefully later in the course
		// If we haven't seen the code panicked we know t should have a valid template assigned
		// we could proceed with creating data and executing the template
		panic(err)
	}

	user := User{
		Name: "John Smith",
		Age: 64,
		Bio: `<script>alert("Haha, you have been h4x0r3d!");</script>`,
	}

	// We call t.Execute() method by providing two arguments
	// 1. an io.Writer to write the output to
	// 2. An interface{} which is the data needed by the template
	// If we were to create an http handler function, we might pass the http.ResponseWriter in as the io.Writer
	// but since this is a command line program, we pass in os.Stdout instead.
	// os.Stdout stands for standard output, and it essentially means out to our terminal. When run fmt.Print,
	// it is using os.Stdout behind he scenes to write to the terminal
	// The second argument is an empty interface{}, everything in go implements empty interface, which means we can
	// pass anything in here including nil; since our template needs the Name field, we pass the user in as the second arg
	err = t.Execute(os.Stdout, user)
	if err != nil{
		panic(err)
	}
}