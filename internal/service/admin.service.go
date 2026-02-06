package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type AdminService struct {
	adminRepository repository.AdminRepo
	redis           *redis.Client
	db              *pgxpool.Pool
}

func NewAdminService(adminRepository repository.AdminRepo, db *pgxpool.Pool, rdb *redis.Client) *AdminService {
	return &AdminService{
		adminRepository: adminRepository,
		redis:           rdb,
		db:              db,
	}
}

func (a AdminService) GetAllMovieAdmin(c context.Context, query dto.PageQuery) ([]dto.AllMovieAdmin, error) {

	if query.Page == 0 {
		query.Page = 1
	}

	offset := (query.Page - 1) * 20

	rkey := fmt.Sprintf("rahman:tickitz:admin:allmovie:page=%d", offset)
	rsc := a.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result []dto.AllMovieAdmin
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

	data, err := a.adminRepository.AllMovieAdmin(c, a.db, offset)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	var response []dto.AllMovieAdmin
	for _, v := range data {
		response = append(response, dto.AllMovieAdmin{
			MovieId:     v.MovieId,
			Thumbnail:   v.Thumbnail,
			MovieName:   v.MovieName,
			ReleaseDate: v.ReleaseDate,
			Genres:      v.Genres,
			Duration:    v.Duration,
		})
	}

	cachestr, err := json.Marshal(response)
	if err != nil {
		log.Println(err.Error())
		log.Println("failed to marshal")
	} else {
		status := a.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil
}
