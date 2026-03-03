package internal

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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

type RelationsData struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

func GetAPIData(id string) (Artist, error) {
	url := "https://groupietrackers.herokuapp.com/api/artists/" + id
	var artist Artist

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching:", err)
		return Artist{}, err
	}

	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&artist)
	if err != nil {
		fmt.Println("Error decoding:", err)
		return Artist{}, err
	}

	return artist, nil
}

func GetAllArtists() ([]Artist, error) {
	url := "https://groupietrackers.herokuapp.com/api/artists"
	var artists []Artist

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching:", err)
		return nil, err
	}

	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&artists)
	if err != nil {
		fmt.Println("Error decoding:", err)
		return nil, err
	}

	return artists, nil
}

func GetArtistByName(name string) (Artist, error) {
	artists, err := GetAllArtists()
	if err != nil {
		return Artist{}, err
	}

	name = strings.ToLower(strings.TrimSpace(name))

	for _, artist := range artists {
		if strings.ToLower(artist.Name) == name {
			return artist, nil
		}
	}

	return Artist{}, fmt.Errorf("artist not found")
}

func GetRelationsData(relationsURL string) (map[string][]string, error) {
	var data RelationsData

	resp, err := http.Get(relationsURL)
	if err != nil {
		fmt.Println("Error fetching relations:", err)
		return nil, err
	}

	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		fmt.Println("Error decoding relations:", err)
		return nil, err
	}

	return data.DatesLocations, nil
}
