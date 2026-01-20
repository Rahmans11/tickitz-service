package model

import "time"

type AllMovieAdmin struct {
	MovieId     int       `db:"id"`
	Thumbnail   string    `db:"thumbnail"`
	MovieName   string    `db:"movie_name"`
	Genres      []string  `db:"genres"`
	ReleaseDate time.Time `db:"release_date"`
	Duration    int       `db:"duration"`
}
