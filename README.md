# Groupie Tracker

Simple Go web‑server that lets you browse and search the
[Groupie Tracker API](https://groupietrackers.herokuapp.com/api) dataset.
It pulls artist information from the public REST endpoints and renders
two HTML templates (`home.html`, `result.html`) to display the data.

## Features

* Fetch all artists and present them in paginated “tabs” on the home page.
* Search for a band by name and show detailed information, members,
  first album, formation year and concert locations/dates.
* Basic error handling and fall‑backs if the API is unavailable.
* Templates and very small server logic – no third‑party dependencies.

## Repository layout

```
go.mod
cmd/
  main.go
internal/
  fetchData.go        // API client and model types
  handleFunctions.go  // http handlers, helpers
templates/
  home.html
  result.html
```

`cmd/main.go` starts the HTTP server on `:8080` and registers the
handlers defined in `internal`.

## Prerequisites

* Go 1.25 or newer installed and on your `PATH`.
* Network access to `https://groupietrackers.herokuapp.com/api`.

## Build & run

From the project root:

```sh
go mod tidy           # ensure module dependencies are up‑to‑date
go build -o gt cmd    # builds binary named `gt` (or any name you prefer)

# or simply:
go run ./cmd

# then open http://localhost:8080/ in your browser
```

The server prints:

```
Server is running in http://localhost:8080/
```

and will serve the home page and `/search` endpoint.

## Functions overview

* `internal.GetAllArtists` – fetches the artist list.
* `internal.GetArtistByName` – looks up an artist by (case‑insensitive)
  name.
* `internal.GetRelationsData` – retrieves the concert‑location map.
* `internal.CreateTabs` – splits an artist slice into pages of 10.

The HTTP handlers are `internal.HandleHome` and
`internal.HandleSearch`; they assemble a `PageData` struct used by the
templates defined in `templates/home.html` and
`templates/result.html`.

## License

This project is released under the MIT License – see [LICENSE](LICENSE).
