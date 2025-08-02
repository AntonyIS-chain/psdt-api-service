package ports

import (
	"context"

	"github.com/AntonyIS-chain/psdt-api-service/internal/core/domain"
)

// APIRepository defines DB operations for managing APIs and their lifecycle events.
type APIRepository interface {
	CreateAPI(ctx context.Context, api *domain.API) (string, error)
	UpdateAPI(ctx context.Context, id string, api *domain.API) error
	GetAPIByID(ctx context.Context, id string) (*domain.API, error)
	ListAPIs(ctx context.Context) ([]domain.API, error)
	DeleteAPI(ctx context.Context, id string) error
	AddLifecycleEvent(ctx context.Context, event *domain.LifecycleEvent) (string, error)
	ListLifecycleEventsByAPI(ctx context.Context, apiID string) ([]domain.LifecycleEvent, error)
	ApproveAPI(ctx context.Context, id string) error
	RejectAPI(ctx context.Context, id string, reason string) error
}

type LoggingService interface {
	Info(message string, fields map[string]interface{})
	Error(message string, fields map[string]interface{})
	Debug(message string, fields map[string]interface{})
	Warn(message string, fields map[string]interface{})
}
