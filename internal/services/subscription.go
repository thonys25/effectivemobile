package services

import (
	"context"
	"database/sql"
	"errors"
	"goeffective/internal/dto"
	"goeffective/internal/entity"
	"goeffective/internal/repository"
)

var (
	ErrSubscriptionNotFound = errors.New("Subscription not found")
)

type SubscriptionService struct {
	repository *repository.SubscriptionRepository
}

func NewSubscriptionService(repository *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{
		repository: repository,
	}
}

func (s *SubscriptionService) List(ctx context.Context) ([]entity.SubscriptionEntity, error) {
	return s.repository.FindAll(ctx)
}

func (s *SubscriptionService) GetById(ctx context.Context, id int) (entity.SubscriptionEntity, error) {
	e, err := s.repository.FindById(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.SubscriptionEntity{}, ErrSubscriptionNotFound
		}
		return entity.SubscriptionEntity{}, err
	}
	return e, nil
}

func (s *SubscriptionService) Create(ctx context.Context, dto dto.CreateSubscriptionDTO) (entity.SubscriptionEntity, error) {
	return s.repository.Create(ctx, dto)
}

func (s *SubscriptionService) Update(ctx context.Context, dto dto.UpdateSubscriptionDTO) (entity.SubscriptionEntity, error) {
	_, err := s.repository.FindById(ctx, dto.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.SubscriptionEntity{}, ErrSubscriptionNotFound
		}
		return entity.SubscriptionEntity{}, err
	}

	return s.repository.Update(ctx, dto)
}

func (s *SubscriptionService) Delete(ctx context.Context, dto dto.DeleteSubscriptionDTO) error {
	rowsAffected, err := s.repository.Delete(ctx, dto)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrSubscriptionNotFound
	}
	return nil
}

func (s *SubscriptionService) GetTotalCost(ctx context.Context, dto dto.FilterSubscriptionDTO) (int, error) {
	return s.repository.GetTotalCost(ctx, dto)
}
