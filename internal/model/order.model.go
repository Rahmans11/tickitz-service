package model

import "time"

type Schedule struct {
	ScheduleId  int       `db:"id"`
	MovieId     int       `db:"movie_id"`
	MovieName   string    `db:"movie_name"`
	Cinema      string    `db:"cinema"`
	City        string    `db:"city"`
	Location    string    `db:"location"`
	ReleaseDate time.Time `db:"show_time"`
}
