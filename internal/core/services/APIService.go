package services

import (
	"context"
	"fmt"
	"time"

	"github.com/AntonyIS-chain/psdt-api-service/internal/adapters/kafka"
	"github.com/AntonyIS-chain/psdt-api-service/internal/core/domain"
	"github.com/AntonyIS-chain/psdt-api-service/internal/core/ports"
	"github.com/google/uuid"
)

type APIManagementService struct {
	repo     ports.APIRepository
	logger   ports.LoggingService
	producer *kafka.KafkaProducer
}

func NewAPIManagementService(repo ports.APIRepository, logger ports.LoggingService, producer *kafka.KafkaProducer) *APIManagementService {
	return &APIManagementService{
		repo:     repo,
		logger:   logger,
		producer: producer,
	}
}

func (s *APIManagementService) CreateAPI(ctx context.Context, api *domain.API) (string, error) {
	api.ID = uuid.New().String()
	api.Status = "DRAFT"
	api.CreatedAt = time.Now().UTC()
	api.UpdatedAt = api.CreatedAt

	if api.OwnerID == "" {
		return "", fmt.Errorf("missing required field: OwnerID")
	}

	id, err := s.repo.CreateAPI(ctx, api)
	if err != nil {
		s.logger.Error("failed to create API", map[string]interface{}{
			"error": err.Error(),
		})
		return "", fmt.Errorf("create API: %w", err)
	}

	// Save lifecycle event with reason
	_, err = s.repo.AddLifecycleEvent(ctx, &domain.LifecycleEvent{
		APIID:     id,
		Status:    domain.LifecycleRejected,
		ActorID:   api.UpdatedBy,
		Message:   "",
		Timestamp: time.Now(),
	})
	if err != nil {
		s.logger.Error("lifecycle event logging failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
	}

	s.logger.Info("API created", map[string]interface{}{
		"id":      id,
		"ownerID": api.OwnerID,
	})

	// Emit APIRegistered event
	event := map[string]interface{}{
		"event": "APIRegistered",
		"data": map[string]string{
			"api_id":     api.ID,
			"name":       api.Name,
			"owner_id":   api.OwnerID,
			"created_at": api.CreatedAt.Format(time.RFC3339),
		},
	}
	_ = s.producer.Publish(ctx, "psdt-api-events", event)

	if err != nil {
		s.logger.Error("Failed to publish APIRegistered event", map[string]interface{}{
			"error": err.Error(),
		})
	}

	return api.ID, nil
}

func (s *APIManagementService) GetAPIByID(ctx context.Context, id string) (*domain.API, error) {
	api, err := s.repo.GetAPIByID(ctx, id)
	if err != nil {
		s.logger.Error("get API failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return nil, fmt.Errorf("get API: %w", err)
	}
	return api, nil
}

func (s *APIManagementService) ListAPIs(ctx context.Context) ([]domain.API, error) {
	apis, err := s.repo.ListAPIs(ctx)
	if err != nil {
		s.logger.Error("list APIs failed", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("list APIs: %w", err)
	}
	return apis, nil
}

func (s *APIManagementService) UpdateAPI(ctx context.Context, id string, updates *domain.API) error {
	updates.UpdatedAt = time.Now().UTC()

	err := s.repo.UpdateAPI(ctx, id, updates)
	if err != nil {
		s.logger.Error("update API failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return fmt.Errorf("update API: %w", err)
	}

	s.logger.Info("API updated", map[string]interface{}{
		"id": id,
	})

	// Emit APIRegistered event
	event := map[string]interface{}{
		"event": "APIUpdated",
		"data": map[string]string{
			"api_id":     updates.ID,
			"name":       updates.Name,
			"owner_id":   updates.OwnerID,
			"updated_at": updates.UpdatedAt.Format(time.RFC3339),
		},
	}
	_ = s.producer.Publish(ctx, "psdt-api-events", event)

	if err != nil {
		s.logger.Error("Failed to publish APIRegistered event", map[string]interface{}{
			"error": err.Error(),
		})
	}

	return nil
}

func (s *APIManagementService) DeleteAPI(ctx context.Context, id string) error {
	err := s.repo.DeleteAPI(ctx, id)
	if err != nil {
		s.logger.Error("delete API failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return fmt.Errorf("delete API: %w", err)
	}

	s.logger.Info("API deleted", map[string]interface{}{
		"id": id,
	})

	return nil
}

func (s *APIManagementService) AddLifecycleEvent(ctx context.Context, event *domain.LifecycleEvent) (string, error) {
	event.APIID = uuid.New().String()
	if event.ActorID == "" || event.Status == "" {
		return "", fmt.Errorf("missing required lifecycle event fields")
	}

	id, err := s.repo.AddLifecycleEvent(ctx, event)
	if err != nil {
		s.logger.Error("failed to add lifecycle event", map[string]interface{}{
			"error":  err.Error(),
			"api_id": event.APIID,
		})
		return "", fmt.Errorf("add lifecycle event: %w", err)
	}

	s.logger.Info("lifecycle event added", map[string]interface{}{
		"id":     id,
		"api_id": event.APIID,
		"status": event.Status,
	})

	return id, nil
}

func (s *APIManagementService) ListLifecycleEventsByAPI(ctx context.Context, apiID string) ([]domain.LifecycleEvent, error) {
	if apiID == "" {
		return nil, fmt.Errorf("missing required API ID")
	}

	events, err := s.repo.ListLifecycleEventsByAPI(ctx, apiID)
	if err != nil {
		s.logger.Error("failed to list lifecycle events", map[string]interface{}{
			"error":  err.Error(),
			"api_id": apiID,
		})
		return nil, fmt.Errorf("list lifecycle events: %w", err)
	}

	return events, nil
}

func (s *APIManagementService) ApproveAPI(ctx context.Context, id string) error {
	api, err := s.repo.GetAPIByID(ctx, id)
	if err != nil {
		s.logger.Error("fetch API failed during approval", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return fmt.Errorf("get API: %w", err)
	}

	api.Status = domain.StatusApproved
	api.UpdatedAt = time.Now()

	if err := s.repo.UpdateAPI(ctx, id, api); err != nil {
		s.logger.Error("approval update failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return fmt.Errorf("approve API: %w", err)
	}

	// Save lifecycle event
	_, err = s.repo.AddLifecycleEvent(ctx, &domain.LifecycleEvent{
		APIID:     id,
		ID:        uuid.NewString(), // Ensure this is unique
		Status:    domain.LifecycleApproved,
		ActorID:   api.UpdatedBy,
		Message:   "API approved",
		Timestamp: time.Now(),
	})

	if err != nil {
		s.logger.Error("lifecycle event logging failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
	}

	s.logger.Info("API approved", map[string]interface{}{
		"id": id,
	})

	// Emit APIApproved event
	event := map[string]interface{}{
		"event": "APIApproved",
		"data": map[string]string{
			"api_id":      api.ID,
			"approved_by": api.UpdatedBy,
			"timestamp":   time.Now().Format(time.RFC3339),
		},
	}
	_ = s.producer.Publish(ctx, "psdt-api-events", event)
	if err != nil {
		s.logger.Error("Failed to publish APIApproved event", map[string]interface{}{
			"error": err.Error(),
		})
	}

	return nil
}

func (s *APIManagementService) RejectAPI(ctx context.Context, id string, reason string) error {
	api, err := s.repo.GetAPIByID(ctx, id)
	if err != nil {
		s.logger.Error("fetch API failed during rejection", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return fmt.Errorf("get API: %w", err)
	}

	api.Status = domain.StatusRejected
	api.UpdatedAt = time.Now()

	if err := s.repo.UpdateAPI(ctx, id, api); err != nil {
		s.logger.Error("rejection update failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
		return fmt.Errorf("reject API: %w", err)
	}

	// Save lifecycle event with reason
	_, err = s.repo.AddLifecycleEvent(ctx, &domain.LifecycleEvent{
		APIID:     id,
		ID:        uuid.NewString(), // Ensure this is unique
		Status:    domain.LifecycleRejected,
		ActorID:   api.UpdatedBy,
		Message:   reason,
		Timestamp: time.Now(),
	})

	if err != nil {
		s.logger.Error("lifecycle event logging failed", map[string]interface{}{
			"error": err.Error(),
			"id":    id,
		})
	}

	s.logger.Info("API rejected", map[string]interface{}{
		"id":     id,
		"reason": reason,
	})

	// Emit APIRejected event
	event := map[string]interface{}{
		"event": "APIRejected",
		"data": map[string]string{
			"api_id":      api.ID,
			"rejected_by": api.UpdatedBy,
			"reason":      reason,
			"timestamp":   time.Now().Format(time.RFC3339),
		},
	}
	_ = s.producer.Publish(ctx, "psdt-api-events", event)
	
	if err != nil {
		s.logger.Error("Failed to publish APIRejected event", map[string]interface{}{
			"error": err.Error(),
		})
	}

	return nil
}
