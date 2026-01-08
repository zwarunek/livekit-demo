package handlers

import (
	"net/http"

	"livekit-backend/internal/models"
	"livekit-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	roomService *services.RoomService
}

func NewRoomHandler(roomService *services.RoomService) *RoomHandler {
	return &RoomHandler{
		roomService: roomService,
	}
}

// ListRooms lists all active rooms
func (h *RoomHandler) ListRooms(c *gin.Context) {
	rooms, err := h.roomService.ListRooms(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "list_rooms_failed",
			Message: err.Error(),
		})
		return
	}

	response := make([]models.RoomResponse, len(rooms))
	for i, room := range rooms {
		response[i] = models.RoomResponse{
			Name:            room.Name,
			SID:             room.Sid,
			NumParticipants: room.NumParticipants,
			MaxParticipants: room.MaxParticipants,
			CreatedAt:       room.CreationTime,
			Metadata:        room.Metadata,
		}
	}

	c.JSON(http.StatusOK, response)
}

// GetRoom gets a specific room by name
func (h *RoomHandler) GetRoom(c *gin.Context) {
	name := c.Param("name")

	room, err := h.roomService.GetRoom(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "get_room_failed",
			Message: err.Error(),
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "room_not_found",
			Message: "Room not found",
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

// DeleteRoom deletes a room
func (h *RoomHandler) DeleteRoom(c *gin.Context) {
	name := c.Param("name")

	if err := h.roomService.DeleteRoom(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "delete_room_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// ListParticipants lists all participants in a room
func (h *RoomHandler) ListParticipants(c *gin.Context) {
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
