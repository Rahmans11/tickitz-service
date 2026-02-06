package service

import (
	"context"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/err"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type OrderService struct {
	orderRepository repository.OrderRepo
	redis           *redis.Client
	db              *pgxpool.Pool
}

func NewOrderService(OrderRepository repository.OrderRepo, db *pgxpool.Pool, rdb *redis.Client) *OrderService {
	return &OrderService{
		orderRepository: OrderRepository,
		redis:           rdb,
		db:              db,
	}
}

func (o *OrderService) GetSchedule(ctx context.Context, filter dto.ScheduleFilter) ([]dto.Schedule, error) {

	if filter.MovieId <= 0 {
		return []dto.Schedule{}, err.MissingParameter
	}

	if filter.Page == 0 {
		filter.Page = 1
	}

	filter.Page = (filter.Page - 1) * 20

	data, e := o.orderRepository.FindSchedule(ctx, o.db, filter)
	if e != nil {
		return nil, e
	}

	var response []dto.Schedule
	for _, v := range data {
		response = append(response, dto.Schedule{
			ScheduleId: v.ScheduleId,
			MovieId:    v.MovieId,
			MovieName:  v.MovieName,
			Cinema:     v.Cinema,
			City:       v.City,
			Location:   v.Location,
			ShowTime:   v.ShowTime,
		})
	}

	return response, nil
}

func (o *OrderService) GetSeat(ctx context.Context) ([]dto.Seats, error) {

	data, e := o.orderRepository.FindSeats(ctx, o.db)
	if e != nil {
		return nil, e
	}

	var response []dto.Seats
	for _, v := range data {
		response = append(response, dto.Seats{
			SeatId:   v.SeatId,
			SeatName: v.SeatName,
		})
	}

	return response, nil
}

func (o *OrderService) GetSoldSeat(ctx context.Context, query dto.SoldSeatFilter) ([]dto.SoldSeats, error) {

	if query.ScheduleId <= 0 {
		return []dto.SoldSeats{}, err.MissingParameter
	}

	data, e := o.orderRepository.FindSoldSeats(ctx, o.db, query.ScheduleId)
	if e != nil {
		return nil, e
	}

	var response []dto.SoldSeats
	for _, v := range data {
		response = append(response, dto.SoldSeats{
			ScheduleId: v.ScheduleId,
			MovieId:    v.MovieId,
			CinemaId:   v.CinemaId,
			SeatPrice:  v.SeatPrice,
			ShowTime:   v.ShowTime,
			SeatId:     v.SeatId,
			SeatName:   v.SeatName,
			OrderId:    v.OrderId,
		})
	}

	return response, nil
}
