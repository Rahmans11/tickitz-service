package service

import (
	"context"
	"fmt"

	"github.com/Rahmans11/tickitz-service/internal/dto"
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

func (o *OrderService) CreateOrder(ctx context.Context, query dto.OrderRequest, userId int) (dto.OrderResponse, error) {

	tx, e := o.db.Begin(ctx)
	if e != nil {
		return dto.OrderResponse{}, fmt.Errorf("failed to begin transaction: %w", e)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback(ctx)
			panic(p)
		}
	}()

	orderId, e := o.orderRepository.InsertPersonalInfo(ctx, tx, query, userId)
	if e != nil {
		tx.Rollback(ctx)
		return dto.OrderResponse{}, e
	}

	cmd, e := o.orderRepository.InsertSeatOrder(ctx, tx, query, orderId)
	if e != nil {
		tx.Rollback(ctx)
		return dto.OrderResponse{}, fmt.Errorf("wrong seat id")
	}

	if cmd.RowsAffected() == 0 {
		return dto.OrderResponse{}, fmt.Errorf("No data updated")
	}

	cmd, e = o.orderRepository.CountTotalPrice(ctx, tx, orderId)
	if e != nil {
		tx.Rollback(ctx)
		return dto.OrderResponse{}, e
	}

	if cmd.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return dto.OrderResponse{}, fmt.Errorf("No data updated")
	}

	result, e := o.orderRepository.ShowOrder(ctx, tx, orderId)
	if e != nil {
		tx.Rollback(ctx)
		return dto.OrderResponse{}, e
	}

	if e = tx.Commit(ctx); e != nil {
		return dto.OrderResponse{}, fmt.Errorf("failed to commit transaction: %w", e)
	}

	response := dto.OrderResponse{
		OrderId:    result.OrderId,
		ScheduleId: result.ScheduleId,
		UserId:     result.UserId,
		MovieId:    result.MovieId,
		MovieName:  result.MovieName,
		Date:       result.Date,
		Time:       result.Time,
		Genres:     result.Genres,
		CinemaId:   result.CinemaId,
		Cinema:     result.Cinema,
		Location:   result.Location,
		TotalSeat:  result.TotalSeat,
		SeatList:   result.SeatList,
		TotalPrice: result.TotalPrice,
		Status:     result.Status,
	}

	return response, nil
}

func (o *OrderService) UpdatePayment(ctx context.Context, userId, orderId, paymentId int) error {

	cmd, e := o.orderRepository.UpdatePayment(ctx, o.db, userId, orderId, paymentId)
	if e != nil {
		return fmt.Errorf("wrong order id")
	}

	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("No data updated")
	}

	return nil
}

func (o *OrderService) CancelOrder(ctx context.Context, userId, orderId int) error {

	cmd, e := o.orderRepository.CancelOrder(ctx, o.db, userId, orderId)
	if e != nil {
		return fmt.Errorf("wrong order id")
	}

	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("No data updated")
	}

	return nil
}
