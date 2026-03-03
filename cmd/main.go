package main

import (
	"fmt"
	"groupie-tracker/internal"
	"html/template"
	"net/http"
)

type PageData struct {
	Artist     internal.Artist
	AllArtists []internal.Artist
	Tabs       [][]internal.Artist
	TabIndices []int
	Relations  map[string][]string
	Error      string
}

var homeTemplate = template.Must(template.ParseFiles("templates/home.html"))
var resultTemplate = template.Must(template.ParseFiles("templates/result.html"))

func main() {

	http.HandleFunc("/", handleHome)
	http.HandleFunc("/search", handleSearch)

	fmt.Println("Server is running in http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}

func createTabs(artists []internal.Artist) ([][]internal.Artist, []int) {
	const artistsPerTab = 10
	var tabs [][]internal.Artist
	var tabIndices []int

	for i := 0; i < len(artists); i += artistsPerTab {
		end := i + artistsPerTab
		if end > len(artists) {
			end = len(artists)
		}
		tabs = append(tabs, artists[i:end])
		tabIndices = append(tabIndices, len(tabIndices)+1)
	}

	return tabs, tabIndices
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	artists, err := internal.GetAllArtists()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tabs, tabIndices := createTabs(artists)

	data := PageData{
		AllArtists: artists,
		Tabs:       tabs,
		TabIndices: tabIndices,
	}

	homeTemplate.Execute(w, data)
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("q")

	if searchQuery == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	artist, err := internal.GetArtistByName(searchQuery)
	if err != nil {
		// Artist not found
		data := PageData{
			Error: "This band does not exists, please search for a different one!",
		}

		resultTemplate.Execute(w, data)
		return
	}

	// Artist found
	// retrieve relations information
	relations, err := internal.GetRelationsData(artist.Relations)
	if err != nil {
		// if relations fail, just leave empty
		relations = make(map[string][]string)
	}

	data := PageData{
		Artist:    artist,
		Relations: relations,
	}

	resultTemplate.Execute(w, data)
}
