package main

import (
	"fmt"
	"groupie-tracker/internal"
	"net/http"
)

func main() {

	http.HandleFunc("/", internal.HandleHome)
	http.HandleFunc("/search", internal.HandleSearch)

	fmt.Println("Server is running in http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}
