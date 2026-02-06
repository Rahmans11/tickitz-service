package repository

import (
	"context"
	"log"

	"github.com/Rahmans11/tickitz-service/internal/model"
)

type AdminRepo interface {
	AllMovieAdmin(c context.Context, db DBTX, offset int) ([]model.AllMovieAdmin, error)
}

type AdminRepository struct {
	//db *pgxpool.Pool
}

func NewAdminRepository() *AdminRepository {
	return &AdminRepository{
		//db: db,
	}
}

func (a AdminRepository) AllMovieAdmin(c context.Context, db DBTX, offset int) ([]model.AllMovieAdmin, error) {

	sqlStr := `
	SELECT m.id, m.movie_poster AS thumbnail, m.movie_name, ARRAY_AGG(g.name ORDER BY g.name) AS "genres", m.release_date, m.duration
	FROM movie_genres mg
	JOIN movies m ON mg.movie_id = m.id
	JOIN genres g ON mg.genre_id = g.id
	GROUP BY m.id, m.movie_poster, m.movie_name, m.release_date, m.duration
	LIMIT 5 OFFSET $1`

	rows, err := db.Query(c, sqlStr, offset)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}
	defer rows.Close()
	var allMovieAdmin []model.AllMovieAdmin
	for rows.Next() {
		var movieAdmin model.AllMovieAdmin
		err := rows.Scan(&movieAdmin.MovieId, &movieAdmin.Thumbnail, &movieAdmin.MovieName,
			&movieAdmin.Genres, &movieAdmin.ReleaseDate, &movieAdmin.Duration)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}
		allMovieAdmin = append(allMovieAdmin, movieAdmin)
	}

	return allMovieAdmin, nil
}
