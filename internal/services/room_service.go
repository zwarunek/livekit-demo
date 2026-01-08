package services

import (
	"context"
	"encoding/json"

	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

type RoomService struct {
	client *lksdk.RoomServiceClient
}

func NewRoomService(hostURL, apiKey, apiSecret string) *RoomService {
	return &RoomService{
		client: lksdk.NewRoomServiceClient(hostURL, apiKey, apiSecret),
	}
}

// CreateSpaceRoom creates a room optimized for audio Spaces
func (r *RoomService) CreateSpaceRoom(ctx context.Context, name string) (*livekit.Room, error) {
	metadata, _ := json.Marshal(map[string]interface{}{
		"type":      "space",
		"audioOnly": true,
	})

	return r.client.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:            name,
		EmptyTimeout:    600, // 10 minutes
		MaxParticipants: 1000,
		Metadata:        string(metadata),
	})
}

// CreateStreamRoom creates a room optimized for livestreaming
func (r *RoomService) CreateStreamRoom(ctx context.Context, name string) (*livekit.Room, error) {
	metadata, _ := json.Marshal(map[string]interface{}{
		"type": "stream",
	})

	return r.client.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:            name,
		EmptyTimeout:    60, // 1 minute
		MaxParticipants: 10000,
		Metadata:        string(metadata),
	})
}

// CreateAVCallRoom creates a room optimized for AV calling
func (r *RoomService) CreateAVCallRoom(ctx context.Context, name, mode string) (*livekit.Room, error) {
	metadata, _ := json.Marshal(map[string]interface{}{
		"type": "av-call",
		"mode": mode,
	})

	return r.client.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:            name,
		EmptyTimeout:    300, // 5 minutes
		MaxParticipants: 100,
		Metadata:        string(metadata),
	})
}

// ListRooms returns all active rooms
func (r *RoomService) ListRooms(ctx context.Context) ([]*livekit.Room, error) {
	res, err := r.client.ListRooms(ctx, &livekit.ListRoomsRequest{})
	if err != nil {
		return nil, err
	}
	return res.Rooms, nil
}

// GetRoom returns a specific room by name
func (r *RoomService) GetRoom(ctx context.Context, name string) (*livekit.Room, error) {
	res, err := r.client.ListRooms(ctx, &livekit.ListRoomsRequest{
		Names: []string{name},
	})
	if err != nil {
		return nil, err
	}
	if len(res.Rooms) == 0 {
		return nil, nil
	}
	return res.Rooms[0], nil
}

// DeleteRoom deletes a room
func (r *RoomService) DeleteRoom(ctx context.Context, name string) error {
	_, err := r.client.DeleteRoom(ctx, &livekit.DeleteRoomRequest{
		Room: name,
	})
	return err
}

// ListParticipants returns all participants in a room
func (r *RoomService) ListParticipants(ctx context.Context, roomName string) ([]*livekit.ParticipantInfo, error) {
	res, err := r.client.ListParticipants(ctx, &livekit.ListParticipantsRequest{
		Room: roomName,
	})
	if err != nil {
		return nil, err
	}
	return res.Participants, nil
}

// GetParticipant returns a specific participant
func (r *RoomService) GetParticipant(ctx context.Context, roomName, identity string) (*livekit.ParticipantInfo, error) {
	return r.client.GetParticipant(ctx, &livekit.RoomParticipantIdentity{
		Room:     roomName,
		Identity: identity,
	})
}

// PromoteToSpeaker upgrades a listener to speaker role
func (r *RoomService) PromoteToSpeaker(ctx context.Context, roomName, identity string) error {
	_, err := r.client.UpdateParticipant(ctx, &livekit.UpdateParticipantRequest{
		Room:     roomName,
		Identity: identity,
		Permission: &livekit.ParticipantPermission{
			CanSubscribe:   true,
			CanPublish:     true,
			CanPublishData: true,
		},
		Metadata: `{"role":"speaker"}`,
	})
	return err
}

// DemoteToListener revokes publishing permissions
func (r *RoomService) DemoteToListener(ctx context.Context, roomName, identity string) error {
	_, err := r.client.UpdateParticipant(ctx, &livekit.UpdateParticipantRequest{
		Room:     roomName,
		Identity: identity,
		Permission: &livekit.ParticipantPermission{
			CanSubscribe:   true,
			CanPublish:     false,
			CanPublishData: true,
		},
		Metadata: `{"role":"listener"}`,
	})
	return err
}

// MuteParticipant mutes a participant's track
func (r *RoomService) MuteParticipant(ctx context.Context, roomName, identity, trackSid string) error {
	_, err := r.client.MutePublishedTrack(ctx, &livekit.MuteRoomTrackRequest{
		Room:     roomName,
		Identity: identity,
		TrackSid: trackSid,
		Muted:    true,
	})
	return err
}

// RemoveParticipant removes a participant from the room
func (r *RoomService) RemoveParticipant(ctx context.Context, roomName, identity string) error {
	_, err := r.client.RemoveParticipant(ctx, &livekit.RoomParticipantIdentity{
		Room:     roomName,
		Identity: identity,
	})
	return err
}
