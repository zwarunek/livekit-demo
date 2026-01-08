package handlers

import (
	"net/http"

	"livekit-backend/internal/models"
	"livekit-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type SpacesHandler struct {
	spacesService *services.SpacesService
}

func NewSpacesHandler(spacesService *services.SpacesService) *SpacesHandler {
	return &SpacesHandler{
		spacesService: spacesService,
	}
}

// CreateSpace creates a new Twitter-style Space
func (h *SpacesHandler) CreateSpace(c *gin.Context) {
	var req models.SpaceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	response, err := h.spacesService.CreateSpace(
		c.Request.Context(),
		req.Name,
		req.HostIdentity,
		req.HostName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "create_space_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// JoinSpace joins a Space as speaker or listener
func (h *SpacesHandler) JoinSpace(c *gin.Context) {
	name := c.Param("name")

	var req models.SpaceJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	response, err := h.spacesService.JoinSpace(
		c.Request.Context(),
		name,
		req.Identity,
		req.Name,
		req.Role,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "join_space_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// PromoteToSpeaker promotes a listener to speaker
func (h *SpacesHandler) PromoteToSpeaker(c *gin.Context) {
	name := c.Param("name")

	var req models.PromoteDemoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	if err := h.spacesService.PromoteToSpeaker(c.Request.Context(), name, req.Identity); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "promote_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "promoted"})
}

// DemoteToListener demotes a speaker to listener
func (h *SpacesHandler) DemoteToListener(c *gin.Context) {
	name := c.Param("name")

	var req models.PromoteDemoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	if err := h.spacesService.DemoteToListener(c.Request.Context(), name, req.Identity); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "demote_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "demoted"})
}

// EndSpace ends a Space
func (h *SpacesHandler) EndSpace(c *gin.Context) {
	name := c.Param("name")

	if err := h.spacesService.EndSpace(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "end_space_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ended"})
}

// GetSpace gets Space information
func (h *SpacesHandler) GetSpace(c *gin.Context) {
	name := c.Param("name")

	room, err := h.spacesService.GetSpaceInfo(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "get_space_failed",
			Message: err.Error(),
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "space_not_found",
			Message: "Space not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.RoomResponse{
		Name:            room.Name,
		SID:             room.Sid,
		NumParticipants: room.NumParticipants,
		MaxParticipants: room.MaxParticipants,
		CreatedAt:       room.CreationTime,
		Metadata:        room.Metadata,
	})
}

// ListSpaceParticipants lists all participants in a Space
func (h *SpacesHandler) ListSpaceParticipants(c *gin.Context) {
	name := c.Param("name")

	participants, err := h.spacesService.ListSpaceParticipants(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "list_participants_failed",
			Message: err.Error(),
		})
		return
	}

	response := make([]models.ParticipantResponse, len(participants))
	for i, p := range participants {
		response[i] = models.ParticipantResponse{
			Identity: p.Identity,
			SID:      p.Sid,
			Name:     p.Name,
			State:    p.State.String(),
			Metadata: p.Metadata,
			JoinedAt: p.JoinedAt,
		}
	}

	c.JSON(http.StatusOK, response)
}
