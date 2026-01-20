package dto

import "time"

type AllMovieAdmin struct {
	MovieId     int       `json:"id"`
	Thumbnail   string    `json:"thumbnail"`
	MovieName   string    `json:"movie_name"`
	Genres      []string  `json:"genres"`
	ReleaseDate time.Time `json:"release_date"`
	Duration    int       `json:"duration"`
}
