package handlers

import (
	"net/http"

	"livekit-backend/internal/models"
	"livekit-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type TokenHandler struct {
	tokenService *services.TokenService
}

func NewTokenHandler(tokenService *services.TokenService) *TokenHandler {
	return &TokenHandler{
		tokenService: tokenService,
	}
}

// GenerateToken generates a participant token based on role
func (h *TokenHandler) GenerateToken(c *gin.Context) {
	var req models.TokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	var token string
	var err error

	switch req.Role {
	case "host":
		token, err = h.tokenService.CreateSpaceHostToken(req.Room, req.Identity, req.Name)
	case "speaker":
		token, err = h.tokenService.CreateSpaceSpeakerToken(req.Room, req.Identity, req.Name)
	case "listener":
		token, err = h.tokenService.CreateSpaceListenerToken(req.Room, req.Identity, req.Name)
	case "broadcaster":
		token, err = h.tokenService.CreateBroadcasterToken(req.Room, req.Identity, req.Name)
	case "participant-audio":
		token, err = h.tokenService.CreateAVCallAudioToken(req.Room, req.Identity, req.Name)
	case "participant-video":
		token, err = h.tokenService.CreateAVCallVideoToken(req.Room, req.Identity, req.Name)
	default:
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_role",
			Message: "Role must be one of: host, speaker, listener, broadcaster, participant-audio, participant-video",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "token_generation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.TokenResponse{
		Token: token,
	})
}
