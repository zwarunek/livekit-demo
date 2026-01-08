package handlers

import (
	"net/http"

	"livekit-backend/internal/models"
	"livekit-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type StreamingHandler struct {
	roomService   *services.RoomService
	tokenService  *services.TokenService
	egressService *services.EgressService
	livekitURL    string
	hlsBaseURL    string
}

func NewStreamingHandler(
	roomService *services.RoomService,
	tokenService *services.TokenService,
	egressService *services.EgressService,
	livekitURL string,
	hlsBaseURL string,
) *StreamingHandler {
	return &StreamingHandler{
		roomService:   roomService,
		tokenService:  tokenService,
		egressService: egressService,
		livekitURL:    livekitURL,
		hlsBaseURL:    hlsBaseURL,
	}
}

// CreateStream creates a new livestream room
func (h *StreamingHandler) CreateStream(c *gin.Context) {
	var req models.StreamCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Create the stream room
	room, err := h.roomService.CreateStreamRoom(c.Request.Context(), req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "create_stream_failed",
			Message: err.Error(),
		})
		return
	}

	// Generate broadcaster token
	token, err := h.tokenService.CreateBroadcasterToken(req.Name, req.BroadcasterIdentity, req.BroadcasterName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "token_generation_failed",
			Message: err.Error(),
		})
		return
	}

	// Start HLS egress
	egress, err := h.egressService.StartVideoHLS(c.Request.Context(), req.Name)
	egressID := ""
	if err == nil && egress != nil {
		egressID = egress.EgressId
	}

	c.JSON(http.StatusCreated, models.StreamCreateResponse{
		Room: models.RoomResponse{
			Name:            room.Name,
			SID:             room.Sid,
			NumParticipants: room.NumParticipants,
			MaxParticipants: room.MaxParticipants,
			CreatedAt:       room.CreationTime,
			Metadata:        room.Metadata,
		},
		BroadcasterToken: token,
		EgressID:         egressID,
	})
}

// GetBroadcasterToken generates a broadcaster token for an existing stream
func (h *StreamingHandler) GetBroadcasterToken(c *gin.Context) {
	name := c.Param("name")

	var req struct {
		Identity string `json:"identity" binding:"required"`
		Name     string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	token, err := h.tokenService.CreateBroadcasterToken(name, req.Identity, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "token_generation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"wsEndpoint": h.livekitURL,
	})
}

// GetHLS returns the HLS playback URL for a stream
func (h *StreamingHandler) GetHLS(c *gin.Context) {
	name := c.Param("name")

	// Check if stream exists
	room, err := h.roomService.GetRoom(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "get_stream_failed",
			Message: err.Error(),
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "stream_not_found",
			Message: "Stream not found",
		})
		return
	}

	// Get active egress
	egresses, err := h.egressService.ListActiveEgress(c.Request.Context(), name)
	egressID := ""
	if err == nil && len(egresses) > 0 {
		egressID = egresses[0].EgressId
	}

	hlsPath := h.egressService.GetStreamHLSPath(name)

	c.JSON(http.StatusOK, models.StreamHLSResponse{
		HLSEndpoint: h.hlsBaseURL + "/" + hlsPath,
		EgressID:    egressID,
	})
}

// EndStream ends a livestream
func (h *StreamingHandler) EndStream(c *gin.Context) {
	name := c.Param("name")

	// Stop all active egress
	egresses, err := h.egressService.ListActiveEgress(c.Request.Context(), name)
	if err == nil {
		for _, eg := range egresses {
			h.egressService.StopEgress(c.Request.Context(), eg.EgressId)
		}
	}

	// Delete the room
	if err := h.roomService.DeleteRoom(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "end_stream_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ended"})
}

// GetStream gets stream information
func (h *StreamingHandler) GetStream(c *gin.Context) {
	name := c.Param("name")

	room, err := h.roomService.GetRoom(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "get_stream_failed",
			Message: err.Error(),
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "stream_not_found",
			Message: "Stream not found",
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
