package repository

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Rahmans11/tickitz-service/internal/model"
)

type MoviesRepo interface {
	FindUpcomingMovie(c context.Context, db DBTX, offset int) ([]model.UpcomingMovie, error)
	FindPopularMovie(c context.Context, db DBTX, offset int) ([]model.PopularMovie, error)
	FindMovieByFilter(c context.Context, db DBTX, genrelist []string, name string, offset int) ([]model.MovieByFilter, error)
	FindMovieDetail(c context.Context, db DBTX, id int) (model.MovieDetail, error)
}

type MoviesRepository struct {
	//db *pgxpool.Pool
}

func NewMoviesRepository() *MoviesRepository {
	return &MoviesRepository{
		//db: db,
	}
}

func (m MoviesRepository) FindUpcomingMovie(c context.Context, db DBTX, offset int) ([]model.UpcomingMovie, error) {

	sqlStr := `SELECT m.id AS movie_id, m.movie_poster, m.movie_name, m.release_date, ARRAY_AGG(g.name ORDER BY g.name) AS "genres"
				FROM movie_genres mg
				JOIN movies m ON mg.movie_id = m.id
				JOIN genres g ON mg.genre_id = g.id
				WHERE m.status = 'UNAVAILABLE' AND m.release_date::date >= CURRENT_DATE
				GROUP BY m.id, m.movie_poster, m.movie_name, m.release_date
				LIMIT 20 OFFSET $1`

	rows, err := db.Query(c, sqlStr, offset)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}
	defer rows.Close()

	var upcomingMovies []model.UpcomingMovie
	for rows.Next() {
		var upcomingMovie model.UpcomingMovie
		err := rows.Scan(&upcomingMovie.MovieId, &upcomingMovie.MoviePoster, &upcomingMovie.MovieName, &upcomingMovie.ReleaseDate, &upcomingMovie.Genres)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}
		upcomingMovies = append(upcomingMovies, upcomingMovie)
	}

	return upcomingMovies, nil
}

func (m MoviesRepository) FindPopularMovie(c context.Context, db DBTX, offset int) ([]model.PopularMovie, error) {

	sqlStr := `SELECT m.id AS movie_id, m.movie_poster, m.movie_name, ARRAY_AGG(g.name ORDER BY g.name) AS "genres"
				FROM movie_genres mg
				JOIN movies m ON mg.movie_id = m.id
				JOIN genres g ON mg.genre_id = g.id
				WHERE m.status = 'AVAILABLE' AND m.popularity > 5000
				GROUP BY m.id, m.movie_poster, m.movie_name
				LIMIT 20 OFFSET $1`

	rows, err := db.Query(c, sqlStr, offset)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}
	defer rows.Close()
	var popularMovies []model.PopularMovie
	for rows.Next() {
		var popularMovie model.PopularMovie
		err := rows.Scan(&popularMovie.MovieId, &popularMovie.MoviePoster, &popularMovie.MovieName, &popularMovie.Genres)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}
		popularMovies = append(popularMovies, popularMovie)
	}

	return popularMovies, nil
}

func (m MoviesRepository) FindMovieByFilter(c context.Context, db DBTX, genrelist []string, name string, offset int) ([]model.MovieByFilter, error) {

	check := make(map[string]bool)

	genres := []string{}

	for _, genre := range genrelist {

		if _, ok := check[genre]; !ok {

			check[genre] = true
			genres = append(genres, genre)
		}

	}

	var args []any
	paramIndex := 1

	var sqlStr strings.Builder
	sqlStr.WriteString(`
	WITH filter_by_genre AS (
    SELECT m.id AS movie_id, m.movie_poster, m.movie_name, g.name AS genre
    FROM movie_genres mg
    JOIN movies m ON mg.movie_id = m.id
    JOIN genres g ON mg.genre_id = g.id
	`)

	if len(genres) > 0 {
		sqlStr.WriteString(fmt.Sprintf("WHERE $%d::text[] @> ARRAY[LOWER(g.name)]", paramIndex))
		args = append(args, genres)
		paramIndex++
	}

	sqlStr.WriteString(`
	GROUP BY m.id, m.movie_poster, m.movie_name, g.name
	)
	`)

	sqlStr.WriteString(`
	SELECT fbg.movie_id, fbg.movie_poster, fbg.movie_name, ARRAY_AGG(fbg.genre ORDER BY fbg.genre)
	FROM filter_by_genre fbg
	`)

	if name != "" {
		sqlStr.WriteString(fmt.Sprintf("WHERE LOWER(fbg.movie_name) LIKE '%%' || $%d || '%%'", paramIndex))
		args = append(args, name)
		paramIndex++
	}

	sqlStr.WriteString(`
	GROUP BY fbg.movie_id, fbg.movie_poster, fbg.movie_name
	`)

	if len(genres) > 0 {
		sqlStr.WriteString(fmt.Sprintf("HAVING COUNT(fbg.genre) = %d", len(genres)))
	}

	sqlStr.WriteString(fmt.Sprintf(`
	LIMIT 20 OFFSET $%d`, paramIndex))
	args = append(args, offset)
	paramIndex++

	log.Println(sqlStr.String())
	rows, err := db.Query(c, sqlStr.String(), args...)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	defer rows.Close()

	var moviesByFilter []model.MovieByFilter
	for rows.Next() {
		var movieByFilter model.MovieByFilter
		err := rows.Scan(&movieByFilter.MovieId, &movieByFilter.MoviePoster, &movieByFilter.MovieName, &movieByFilter.Genres)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}

		moviesByFilter = append(moviesByFilter, movieByFilter)
	}

	return moviesByFilter, nil
}

func (m MoviesRepository) FindMovieDetail(c context.Context, db DBTX, id int) (model.MovieDetail, error) {
	movieDetail := model.MovieDetail{}

	sqlStr :=
		`	
	SELECT m.id, m.movie_background, m.movie_poster, m.movie_name,
	ARRAY_AGG(g.name ORDER BY g.name) AS "genres",
	m.release_date, d.first_name || ' ' || d.last_name AS director, m.duration ,
	ARRAY_AGG(DISTINCT(a.first_name || ' ' || a.last_name)) AS cast_list,
	m.synopsis
	FROM movies m
	JOIN directors d ON m.director_id = d.id
	JOIN movie_genres mg ON m.id = mg.movie_id
	JOIN genres g ON mg.genre_id = g.id
	JOIN actor_cast ac ON m.id = ac.movie_id
	JOIN actors a ON ac.actor_id = a.id
	WHERE m.id = $1
	GROUP BY m.id, m.movie_background, m.movie_poster, m.movie_name, m.duration, 
	m.synopsis, d.first_name, d.last_name, m.release_date
	`

	err := db.QueryRow(c, sqlStr, id).Scan(&movieDetail.MovieId, &movieDetail.MovieBackground, &movieDetail.MoviePoster,
		&movieDetail.MovieName, &movieDetail.Genres, &movieDetail.ReleaseDate, &movieDetail.Director, &movieDetail.Duration, &movieDetail.ActorCast, &movieDetail.Synopsis)
	if err != nil {
		log.Println(err.Error())
		return model.MovieDetail{}, err
	}

	return movieDetail, nil
}
