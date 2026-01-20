package model

import "time"

type UpcomingMovie struct {
	MovieId     int       `db:"movie id"`
	MoviePoster string    `db:"movie_poster"`
	MovieName   string    `db:"movie_name"`
	ReleaseDate time.Time `db:"release_date"`
	Genres      []string  `db:"genres"`
}

type PopularMovie struct {
	MovieId     int      `db:"movie id"`
	MoviePoster string   `db:"movie_poster"`
	MovieName   string   `db:"movie_name"`
	Genres      []string `db:"genres"`
}

type MovieByFilter struct {
	MovieId     int      `db:"movie id"`
	MoviePoster string   `db:"movie_poster"`
	MovieName   string   `db:"movie_name"`
	Genres      []string `db:"genres"`
}

type MovieDetail struct {
	MovieId         int       `db:"movie id"`
	MovieBackground string    `db:"movie_background"`
	MoviePoster     string    `db:"movie_poster"`
	MovieName       string    `db:"movie_name"`
	ReleaseDate     time.Time `db:"release_date"`
	Genres          []string  `db:"genres"`
	Director        string    `db:"director"`
	Duration        int       `db:"duration"`
	ActorCast       string    `db:"cast_list"`
	Synopsis        string    `db:"synopsis"`
}
