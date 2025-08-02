package db

import (
	"context"
	"fmt"
	"time"

	"github.com/AntonyIS-chain/psdt-api-service/internal/core/domain"
	"gorm.io/gorm"
)

type APIRepositoryImpl struct {
	db *gorm.DB
}

func NewAPIRepository(db *gorm.DB) *APIRepositoryImpl {
	return &APIRepositoryImpl{db: db}
}

// CreateAPI inserts a new API record
func (r *APIRepositoryImpl) CreateAPI(ctx context.Context, api *domain.API) (string, error) {
	if err := r.db.WithContext(ctx).Create(api).Error; err != nil {
		return "", fmt.Errorf("failed to create API: %w", err)
	}
	return api.ID, nil
}

// UpdateAPI updates an existing API
func (r *APIRepositoryImpl) UpdateAPI(ctx context.Context, id string, api *domain.API) error {
	result := r.db.WithContext(ctx).Model(&domain.API{}).Where("id = ?", id).Updates(api)
	if result.Error != nil {
		return fmt.Errorf("failed to update API: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetAPIByID fetches an API by ID
func (r *APIRepositoryImpl) GetAPIByID(ctx context.Context, id string) (*domain.API, error) {
	var api domain.API
	if err := r.db.WithContext(ctx).First(&api, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to get API by ID: %w", err)
	}
	return &api, nil
}

// ListAPIs fetches all APIs
func (r *APIRepositoryImpl) ListAPIs(ctx context.Context) ([]domain.API, error) {
	var apis []domain.API
	if err := r.db.WithContext(ctx).Find(&apis).Error; err != nil {
		return nil, fmt.Errorf("failed to list APIs: %w", err)
	}
	return apis, nil
}

// DeleteAPI deletes an API by ID
func (r *APIRepositoryImpl) DeleteAPI(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.API{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete API: %w", err)
	}
	return nil
}

// AddLifecycleEvent adds a new lifecycle event to an API
func (r *APIRepositoryImpl) AddLifecycleEvent(ctx context.Context, event *domain.LifecycleEvent) (string, error) {
	if err := r.db.WithContext(ctx).Create(event).Error; err != nil {
		return "", fmt.Errorf("failed to add lifecycle event: %w", err)
	}
	return event.ID, nil
}

// ListLifecycleEventsByAPI fetches all lifecycle events for a given API ID
func (r *APIRepositoryImpl) ListLifecycleEventsByAPI(ctx context.Context, apiID string) ([]domain.LifecycleEvent, error) {
	var events []domain.LifecycleEvent
	if err := r.db.WithContext(ctx).Where("api_id = ?", apiID).Find(&events).Error; err != nil {
		return nil, fmt.Errorf("failed to list lifecycle events for API: %w", err)
	}
	return events, nil
}

func (r *APIRepositoryImpl) ApproveAPI(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Model(&domain.API{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     "APPROVED",
			"updated_at": time.Now().UTC(),
		})
	if result.Error != nil {
		return fmt.Errorf("failed to approve API: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no API found with id: %s", id)
	}
	return nil
}

func (r *APIRepositoryImpl) RejectAPI(ctx context.Context, id string, reason string) error {
	result := r.db.WithContext(ctx).Model(&domain.API{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     "REJECTED",
			"updated_at": time.Now().UTC(),
		})
	if result.Error != nil {
		return fmt.Errorf("failed to reject API: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no API found with id: %s", id)
	}
	return nil
}
