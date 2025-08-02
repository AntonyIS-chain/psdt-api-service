package domain

import "time"

type APIStatus string

const (
	StatusDraft      APIStatus = "DRAFT"
	StatusPending    APIStatus = "PENDING_APPROVAL"
	StatusApproved   APIStatus = "APPROVED"
	StatusRejected   APIStatus = "REJECTED"
	StatusArchived   APIStatus = "ARCHIVED"
	StatusDeprecated APIStatus = "DEPRECATED"
)

type LifecycleStatus string

const (
	LifecycleSubmitted LifecycleStatus = "SUBMITTED"
	LifecycleApproved  LifecycleStatus = "APPROVED"
	LifecycleRejected  LifecycleStatus = "REJECTED"
)

type API struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Status      APIStatus `json:"status"`    // DRAFT, PENDING_APPROVAL, APPROVED, DEPRECATED
	SpecType    string    `json:"spec_type"` // OPENAPI, GRAPHQL
	SpecURL     string    `json:"spec_url"`
	Description string    `json:"description"`
	OwnerID     string    `json:"owner_id"` // Developer who owns it
	TribeID     string    `json:"tribe_id"`
	SquadID     string    `json:"squad_id"` // Team that maintains the API

	CreatedBy string `json:"created_by"` // Developer ID or system
	UpdatedBy string `json:"updated_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	IsPublic bool     `json:"is_public"`                              // Indicates if API is discoverable in public catalog
	Tags     []string `json:"tags" gorm:"type:jsonb;serializer:json"` // Optional metadata: ["payments", "identity"]
}

type LifecycleEvent struct {
	ID        string
	APIID     string
	Status    LifecycleStatus 
	ActorID   string
	Message   string
	Timestamp time.Time
}

type APIRegisteredEvent struct {
	APIID      string `json:"api_id"`
	Name       string `json:"name"`
	OwnerEmail string `json:"owner_email"`
	Timestamp  int64  `json:"timestamp"`
}

type APIApprovedEvent struct {
	APIID      string `json:"api_id"`
	ApprovedBy string `json:"approved_by"`
	Timestamp  int64  `json:"timestamp"`
}

type APIRejectedEvent struct {
	APIID      string `json:"api_id"`
	RejectedBy string `json:"rejected_by"`
	Reason     string `json:"reason"`
	Timestamp  int64  `json:"timestamp"`
}

type APIUpdatedEvent struct {
	APIID     string `json:"api_id"`
	UpdatedBy string `json:"updated_by"`
	Timestamp int64  `json:"timestamp"`
}
