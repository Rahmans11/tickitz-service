package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/redis/go-redis/v9"
)

type MoviesService struct {
	moviesRepository *repository.MoviesRepository
	redis            *redis.Client
}

func NewMoviesService(moviesRepository *repository.MoviesRepository, rdb *redis.Client) *MoviesService {
	return &MoviesService{
		moviesRepository: moviesRepository,
		redis:            rdb,
	}
}

func (m MoviesService) GetUpcomingMovie(c context.Context, query dto.PageQuery) ([]dto.UpcomingMovie, error) {

	if query.Page == 0 {
		query.Page = 1
	}

	offset := (query.Page - 1) * 20

	rkey := fmt.Sprintf("rahman:tickitz:movies:upcoming:page=%d", offset)
	rsc := m.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result []dto.UpcomingMovie
		cache, err := rsc.Bytes()
		if err != nil {
			log.Println(err.Error())
		} else {
			err := json.Unmarshal(cache, &result)
			if err != nil {
				log.Println(err.Error())
			} else {
				return result, nil
			}
		}
	}

	if rsc.Err() == redis.Nil {
		log.Println("profile cache miss")
	}

	data, err := m.moviesRepository.FindUpcomingMovie(c, offset)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	var response []dto.UpcomingMovie
	for _, v := range data {
		response = append(response, dto.UpcomingMovie{
			MovieId:     v.MovieId,
			MoviePoster: v.MoviePoster,
			MovieName:   v.MovieName,
			ReleaseDate: v.ReleaseDate,
			Genres:      v.Genres,
		})
	}

	cachestr, err := json.Marshal(response)
	if err != nil {
		log.Println(err.Error())
		log.Println("failed to marshal")
	} else {
		status := m.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil
}

func (m MoviesService) GetPopularMovie(c context.Context, query dto.PageQuery) ([]dto.PopularMovie, error) {

	if query.Page == 0 {
		query.Page = 1
	}

	offset := (query.Page - 1) * 20

	rkey := fmt.Sprintf("rahman:tickitz:movies:popular:page=%d", offset)
	rsc := m.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result []dto.PopularMovie
		cache, err := rsc.Bytes()
		if err != nil {
			log.Println(err.Error())
		} else {
			err := json.Unmarshal(cache, &result)
			if err != nil {
				log.Println(err.Error())
			} else {
				return result, nil
			}
		}
	}

	if rsc.Err() == redis.Nil {
		log.Println("profile cache miss")
	}

	data, err := m.moviesRepository.FindPopularMovie(c, offset)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	var response []dto.PopularMovie
	for _, v := range data {
		response = append(response, dto.PopularMovie{
			MovieId:     v.MovieId,
			MoviePoster: v.MoviePoster,
			MovieName:   v.MovieName,
			Genres:      v.Genres,
		})
	}

	cachestr, err := json.Marshal(response)
	if err != nil {
		log.Println(err.Error())
		log.Println("failed to marshal")
	} else {
		status := m.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil

}

func (m MoviesService) GetMovieByFilter(c context.Context, query dto.MoviesQuery) ([]dto.MovieByFilter, error) {

	name := query.Title

	genrelist := query.Genre

	for i, v := range genrelist {
		genrelist[i] = strings.ToLower(v)
	}

	if query.Page == 0 {
		query.Page = 1
	}

	offset := (query.Page - 1) * 20

	rkey := fmt.Sprintf("rahman:tickitz:movies:search=%v&genre=%v&page=%d", query.Title, query.Genre, offset)
	rsc := m.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result []dto.MovieByFilter
		cache, err := rsc.Bytes()
		if err != nil {
			log.Println(err.Error())
		} else {
			err := json.Unmarshal(cache, &result)
			if err != nil {
				log.Println(err.Error())
			} else {
				return result, nil
			}
		}
	}

	if rsc.Err() == redis.Nil {
		log.Println("profile cache miss")
	}

	data, err := m.moviesRepository.FindMovieByFilter(c, genrelist, name, offset)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	log.Println(data)
	var response []dto.MovieByFilter
	for _, v := range data {
		response = append(response, dto.MovieByFilter{
			MovieId:     v.MovieId,
			MoviePoster: v.MoviePoster,
			MovieName:   v.MovieName,
			Genres:      v.Genres,
		})
	}

	cachestr, err := json.Marshal(response)
	if err != nil {
		log.Println(err.Error())
		log.Println("failed to marshal")
	} else {
		status := m.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil

}

func (m MoviesService) GetMovieDetail(c context.Context, param dto.MoviesParam) (dto.MovieDetail, error) {

	id := param.Id

	rkey := fmt.Sprintf("rahman:tickitz:movies:%d", id)

	rsc := m.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result dto.MovieDetail
		cache, err := rsc.Bytes()
		if err != nil {
			log.Println(err.Error())
		} else {
			err := json.Unmarshal(cache, &result)
			if err != nil {
				log.Println(err.Error())
			} else {
				return result, nil
			}
		}
	}

	if rsc.Err() == redis.Nil {
		log.Println("profile cache miss")
	}

	data, err := m.moviesRepository.FindMovieDetail(c, id)
	if err != nil {
		log.Println(err)
		return dto.MovieDetail{}, err
	}

	response := dto.MovieDetail{
		MovieId:         data.MovieId,
		MovieBackground: data.MovieBackground,
		MoviePoster:     data.MoviePoster,
		MovieName:       data.MovieName,
		Genres:          data.Genres,
		ReleaseDate:     data.ReleaseDate,
		Director:        data.Director,
		Duration:        data.Duration,
		ActorCast:       data.ActorCast,
		Synopsis:        data.Synopsis,
	}

	cachestr, err := json.Marshal(response)
	if err != nil {
		log.Println(err.Error())
		log.Println("failed to marshal")
	} else {
		status := m.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil

}
