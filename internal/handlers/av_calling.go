package handlers

import (
	"net/http"

	"livekit-backend/internal/models"
	"livekit-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type AVCallingHandler struct {
	roomService  *services.RoomService
	tokenService *services.TokenService
	livekitURL   string
}

func NewAVCallingHandler(
	roomService *services.RoomService,
	tokenService *services.TokenService,
	livekitURL string,
) *AVCallingHandler {
	return &AVCallingHandler{
		roomService:  roomService,
		tokenService: tokenService,
		livekitURL:   livekitURL,
	}
}

// CreateCall creates a new AV call room
func (h *AVCallingHandler) CreateCall(c *gin.Context) {
	var req models.AVCallCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Validate mode
	if req.Mode != "audio" && req.Mode != "video" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_mode",
			Message: "Mode must be 'audio' or 'video'",
		})
		return
	}

	// Create the AV call room
	room, err := h.roomService.CreateAVCallRoom(c.Request.Context(), req.Name, req.Mode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "create_call_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.AVCallCreateResponse{
		Room: models.RoomResponse{
			Name:            room.Name,
			SID:             room.Sid,
			NumParticipants: room.NumParticipants,
			MaxParticipants: room.MaxParticipants,
			CreatedAt:       room.CreationTime,
			Metadata:        room.Metadata,
		},
		Mode: req.Mode,
	})
}

// JoinCall joins an AV call
func (h *AVCallingHandler) JoinCall(c *gin.Context) {
	name := c.Param("name")

	var req models.AVCallJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Get room to determine mode
	room, err := h.roomService.GetRoom(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "get_call_failed",
			Message: err.Error(),
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "call_not_found",
			Message: "Call not found",
		})
		return
	}

	// Determine mode from room metadata (default to video)
	mode := "video"
	// Parse metadata to get mode if needed
	// For simplicity, we'll allow the client to specify or default to video

	var token string
	if mode == "audio" {
		token, err = h.tokenService.CreateAVCallAudioToken(name, req.Identity, req.Name)
	} else {
		token, err = h.tokenService.CreateAVCallVideoToken(name, req.Identity, req.Name)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "token_generation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AVCallJoinResponse{
		Token:      token,
		WSEndpoint: h.livekitURL,
		Mode:       mode,
	})
}

// EndCall ends an AV call
func (h *AVCallingHandler) EndCall(c *gin.Context) {
	name := c.Param("name")

	if err := h.roomService.DeleteRoom(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "end_call_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ended"})
}

// GetCall gets AV call information
func (h *AVCallingHandler) GetCall(c *gin.Context) {
	name := c.Param("name")

	room, err := h.roomService.GetRoom(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "get_call_failed",
			Message: err.Error(),
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "call_not_found",
			Message: "Call not found",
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

// ListCallParticipants lists all participants in an AV call
func (h *AVCallingHandler) ListCallParticipants(c *gin.Context) {
	name := c.Param("name")

	participants, err := h.roomService.ListParticipants(c.Request.Context(), name)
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
