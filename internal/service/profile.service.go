package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type ProfileService struct {
	profileRepository *repository.ProfileRepository
	redis             *redis.Client
	db                *pgxpool.Pool
}

func NewProfileService(profileRepository *repository.ProfileRepository, db *pgxpool.Pool, rdb *redis.Client) *ProfileService {
	return &ProfileService{
		profileRepository: profileRepository,
		redis:             rdb,
		db:                db,
	}
}

func (p *ProfileService) GetProfile(ctx context.Context, id int) (dto.Profile, error) {

	rkey := fmt.Sprintf("rahman:tickitz:profile:%d", id)
	rsc := p.redis.Get(ctx, rkey)

	if rsc.Err() == nil {
		var result dto.Profile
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

	data, err := p.profileRepository.FindProfile(ctx, id)
	if err != nil {
		return dto.Profile{}, err
	}

	response := dto.Profile{
		UserId:       data.UserId,
		FirstName:    data.FirstName,
		LastName:     data.LastName,
		Email:        data.Email,
		PhoneNumber:  data.PhoneNumber,
		PointUser:    data.PointUser,
		ProfilePhoto: data.ProfilePhoto,
	}

	cachestr, err := json.Marshal(response)
	if err != nil {
		log.Println(err.Error())
		log.Println("failed to marshal")
	} else {
		status := p.redis.Set(ctx, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil
}

func (p *ProfileService) UpdateProfile(ctx context.Context, data dto.EditProfile, id int) error {

	tx, err := p.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			tx.Rollback(ctx)
		}
	}()

	cmd, e := p.profileRepository.EditProfile(ctx, data, id)
	if e != nil {
		return e
	}

	rkey := fmt.Sprintf("rahman:tickitz:profile:%d", id)
	deleted, err := p.redis.Del(ctx, rkey).Result()
	if err != nil {
		return err
	}

	if deleted == 0 {
		fmt.Printf("Key %s not found in Redis (or already deleted)\n", rkey)
	} else {
		fmt.Printf("Key %s deleted successfully\n", rkey)
	}

	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("No data updated")
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (p *ProfileService) GetPhoto(ctx context.Context, id int) (string, error) {

	data, err := p.profileRepository.FindPhoto(ctx, id)
	if err != nil {
		return "", err
	}

	photo := data

	return photo, nil
}
