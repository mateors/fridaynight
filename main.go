package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func init() {
	//fmt.Println("one")
}

func main() {

	http.HandleFunc("/", homePage) //route

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("assets"))))

	http.ListenAndServe(":8080", nil) //server
}

func homePage(w http.ResponseWriter, r *http.Request) {

	//template.Must(template.New("html").Parse("")).Execute(w, nil)
	ptmp, err := template.ParseFiles("gohtml/index.html")
	if err != nil {
		fmt.Println("Error parsing template:", err)
		return
	}

	ptmp.Execute(w, nil)

	//fmt.Fprintf(w, "<html><head><title>Hello</title></head><body><h1 style='color:red'>Welcome to golang friday night</h1></body></html>")

}
