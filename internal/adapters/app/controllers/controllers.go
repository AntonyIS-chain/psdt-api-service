package controllers

import (
	"net/http"

	"github.com/AntonyIS-chain/psdt-api-service/internal/core/domain"
	"github.com/AntonyIS-chain/psdt-api-service/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type APIController struct {
	service ports.APIRepository
}

func NewAPIController(service ports.APIRepository) *APIController {
	return &APIController{service: service}
}

// POST /apis
func (ac *APIController) CreateAPI(ctx *gin.Context) {
	var api domain.API
	if err := ctx.ShouldBindJSON(&api); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := ac.service.CreateAPI(ctx, &api)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": id})
}

// GET /apis/:id
func (ac *APIController) GetAPIByID(ctx *gin.Context) {
	id := ctx.Param("id")

	api, err := ac.service.GetAPIByID(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, api)
}

// GET /apis
func (ac *APIController) ListAPIs(ctx *gin.Context) {
	apis, err := ac.service.ListAPIs(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, apis)
}

// PUT /apis/:id
func (ac *APIController) UpdateAPI(ctx *gin.Context) {
	id := ctx.Param("id")
	var api domain.API

	if err := ctx.ShouldBindJSON(&api); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := ac.service.UpdateAPI(ctx, id, &api)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusOK)
}

// DELETE /apis/:id
func (ac *APIController) DeleteAPI(ctx *gin.Context) {
	id := ctx.Param("id")

	err := ac.service.DeleteAPI(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}

// POST /apis/:id/lifecycle
func (ac *APIController) AddLifecycleEvent(ctx *gin.Context) {
	apiID := ctx.Param("id")
	var event domain.LifecycleEvent

	if err := ctx.ShouldBindJSON(&event); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event.APIID = apiID

	id, err := ac.service.AddLifecycleEvent(ctx, &event)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": id})
}

// GET /apis/:id/lifecycle
func (ac *APIController) ListLifecycleEvents(ctx *gin.Context) {
	apiID := ctx.Param("id")

	events, err := ac.service.ListLifecycleEventsByAPI(ctx, apiID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, events)
}

func (c *APIController) ApproveAPI(ctx *gin.Context) {
	id := ctx.Param("id")
	err := c.service.ApproveAPI(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "API approved successfully"})
}

func (c *APIController) RejectAPI(ctx *gin.Context) {
	id := ctx.Param("id")

	var body struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Rejection reason is required"})
		return
	}

	err := c.service.RejectAPI(ctx, id, body.Reason)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "API rejected successfully"})
}
