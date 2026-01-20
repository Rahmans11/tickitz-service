package dto

import "time"

type MoviesParam struct {
	Id int `uri:"id"`
	//Slug string `uri:"slug"`
}

type PageQuery struct {
	Page int `form:"page,omitempty"`
}

type MoviesQuery struct {
	Title string   `form:"title,omitempty"`
	Genre []string `form:"genre,omitempty"`
	Page  int      `form:"page,omitempty"`
}

type UpcomingMovie struct {
	MovieId     int       `json:"movie_id"`
	MoviePoster string    `json:"movie_poster"`
	MovieName   string    `json:"movie_name"`
	ReleaseDate time.Time `json:"release_date"`
	Genres      []string  `json:"genres"`
}

type PopularMovie struct {
	MovieId     int      `json:"movie_id"`
	MoviePoster string   `json:"movie_poster"`
	MovieName   string   `json:"movie_name"`
	Genres      []string `json:"genres"`
}

type MovieByFilter struct {
	MovieId     int      `json:"movie_id"`
	MoviePoster string   `json:"movie_poster"`
	MovieName   string   `json:"movie_name"`
	Genres      []string `json:"genres"`
}

type MovieDetail struct {
	MovieId         int       `json:"movie id"`
	MovieBackground string    `json:"movie_background"`
	MoviePoster     string    `json:"movie_poster"`
	MovieName       string    `json:"movie_name"`
	Genres          []string  `json:"genres"`
	ReleaseDate     time.Time `json:"release_date"`
	Director        string    `json:"director"`
	Duration        int       `json:"duration"`
	ActorCast       string    `json:"cast_list"`
	Synopsis        string    `json:"synopsis"`
}
