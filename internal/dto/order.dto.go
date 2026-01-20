package dto

import "time"

type Schedule struct {
	ScheduleId  int       `json:"id"`
	MovieId     int       `json:"movie_id"`
	MovieName   string    `json:"movie_name"`
	Cinema      string    `json:"cinema"`
	City        string    `json:"city"`
	Location    string    `json:"location"`
	ReleaseDate time.Time `json:"show_time"`
}
