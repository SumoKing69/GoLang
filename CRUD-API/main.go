package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type movie struct {
	Title    string    `json:"title"`
	Director *Director `json:"director"`
	ID       string    `json:"id"`
	UID      string    `json:"uid"`
}

type Director struct {
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

var movies []movie

func main() {
	mux := chi.NewRouter()

	fmt.Println("Preloading the movies...")

	movies = append(movies, movie{ID: "1", UID: "12345", Title: "The Holdovers", Director: &Director{FirstName: "Steven", LastName: "Spilberg"}})
	movies = append(movies, movie{ID: "2", UID: "67891", Title: "Crime 101", Director: &Director{FirstName: "Matrin", LastName: "Sorcese"}})

	mux.Get("/movies", getMovie)
	mux.Get("/movies/{id}", getMovieByID)
	mux.Post("/movies", addMovie)
	mux.Put("/movies/{id}", updateMovie)
	mux.Delete("/movies/{id}", deleteMovie)

	http.ListenAndServe(":8080", mux)
}
