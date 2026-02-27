package main

import (
	"fmt"
	"groupie-tracker/internal"
	"html/template"
	"net/http"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func main() {

	http.HandleFunc("/", handleIndex)

	fmt.Println("Server is running in http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	numArtist := "1"
	artist, err := internal.GetAPIData(numArtist)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tmpl.Execute(w, artist)
}
