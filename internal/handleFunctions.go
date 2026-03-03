package internal

import (
	"net/http"
	"text/template"
)

type PageData struct {
	Artist     Artist
	AllArtists []Artist
	Tabs       [][]Artist
	TabIndices []int
	Relations  map[string][]string
	Error      string
}

var homeTemplate = template.Must(template.ParseFiles("templates/home.html"))
var resultTemplate = template.Must(template.ParseFiles("templates/result.html"))

func CreateTabs(artists []Artist) ([][]Artist, []int) {
	const artistsPerTab = 10
	var tabs [][]Artist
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

func HandleHome(w http.ResponseWriter, r *http.Request) {
	artists, err := GetAllArtists()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tabs, tabIndices := CreateTabs(artists)

	data := PageData{
		AllArtists: artists,
		Tabs:       tabs,
		TabIndices: tabIndices,
	}

	homeTemplate.Execute(w, data)
}

func HandleSearch(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("q")

	if searchQuery == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	artist, err := GetArtistByName(searchQuery)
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
	relations, err := GetRelationsData(artist.Relations)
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
