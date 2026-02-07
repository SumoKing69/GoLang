package main

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

func getMovieByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := chi.URLParam(r, "id")
	for index, _ := range movies {
		if movies[index].ID == id {
			json.NewEncoder(w).Encode(movies[index])
			break
		}
	}
}

func addMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var MovieToAdd movie
	_ = json.NewDecoder(r.Body).Decode(&MovieToAdd)
	MovieToAdd.ID = strconv.Itoa(rand.IntN(10000))
	movies = append(movies, MovieToAdd)
	json.NewEncoder(w).Encode(movies)
}

func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := chi.URLParam(r , "id")

	var updatedMovie movie
	_ = json.NewDecoder(r.Body).Decode(&updatedMovie)

	for index, item := range movies {
		if item.ID == id {
			movies = append(movies[:index], movies[index+1:]...)
			updatedMovie.ID = id
			movies = append(movies, updatedMovie)
			json.NewEncoder(w).Encode(updatedMovie)
			break
		}
	}
}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := chi.URLParam(r , "id")

	for index, item := range movies {
		if item.ID == id {
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}
}
