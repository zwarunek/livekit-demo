package services

import (
	"context"

	"livekit-backend/internal/models"

	"github.com/livekit/protocol/livekit"
)

type SpacesService struct {
	tokenService  *TokenService
	roomService   *RoomService
	egressService *EgressService
	livekitURL    string
	hlsBaseURL    string
	maxWebRTCListeners int
}

func NewSpacesService(
	tokenService *TokenService,
	roomService *RoomService,
	egressService *EgressService,
	livekitURL string,
	hlsBaseURL string,
) *SpacesService {
	return &SpacesService{
		tokenService:       tokenService,
		roomService:        roomService,
		egressService:      egressService,
		livekitURL:         livekitURL,
		hlsBaseURL:         hlsBaseURL,
		maxWebRTCListeners: 500,
	}
}

// CreateSpace creates a new audio Space with HLS egress
func (s *SpacesService) CreateSpace(ctx context.Context, name, hostIdentity, hostName string) (*models.SpaceCreateResponse, error) {
	// Create the room
	room, err := s.roomService.CreateSpaceRoom(ctx, name)
	if err != nil {
		return nil, err
	}

	// Generate host token
	token, err := s.tokenService.CreateSpaceHostToken(name, hostIdentity, hostName)
	if err != nil {
		return nil, err
	}

	// Start HLS egress
	egress, err := s.egressService.StartAudioOnlyHLS(ctx, name)
	egressID := ""
	if err == nil && egress != nil {
		egressID = egress.EgressId
	}

	return &models.SpaceCreateResponse{
		Room: models.RoomResponse{
			Name:            room.Name,
			SID:             room.Sid,
			NumParticipants: room.NumParticipants,
			MaxParticipants: room.MaxParticipants,
			CreatedAt:       room.CreationTime,
			Metadata:        room.Metadata,
		},
		HostToken: token,
		EgressID:  egressID,
	}, nil
}

// JoinSpace determines whether to return WebRTC token or HLS URL based on capacity
func (s *SpacesService) JoinSpace(ctx context.Context, roomName, identity, name, role string) (*models.SpaceJoinResponse, error) {
	// Hosts and speakers always get WebRTC
	if role == "host" || role == "speaker" {
		token, err := s.tokenService.CreateSpaceSpeakerToken(roomName, identity, name)
		if err != nil {
			return nil, err
		}
		return &models.SpaceJoinResponse{
			Type:       "webrtc",
			Token:      token,
			WSEndpoint: s.livekitURL,
		}, nil
	}

	// For listeners, check current participant count
	participants, err := s.roomService.ListParticipants(ctx, roomName)
	if err != nil {
		return nil, err
	}

	webrtcCount := len(participants)

	// If under threshold, use WebRTC
	if webrtcCount < s.maxWebRTCListeners {
		token, err := s.tokenService.CreateSpaceListenerToken(roomName, identity, name)
		if err != nil {
			return nil, err
		}
		return &models.SpaceJoinResponse{
			Type:       "webrtc",
			Token:      token,
			WSEndpoint: s.livekitURL,
		}, nil
	}

	// Otherwise, return HLS endpoint
	hlsPath := s.egressService.GetSpaceHLSPath(roomName)
	return &models.SpaceJoinResponse{
		Type:        "hls",
		HLSEndpoint: s.hlsBaseURL + "/" + hlsPath,
	}, nil
}

// PromoteToSpeaker promotes a listener to speaker
func (s *SpacesService) PromoteToSpeaker(ctx context.Context, roomName, identity string) error {
	return s.roomService.PromoteToSpeaker(ctx, roomName, identity)
}

// DemoteToListener demotes a speaker to listener
func (s *SpacesService) DemoteToListener(ctx context.Context, roomName, identity string) error {
	return s.roomService.DemoteToListener(ctx, roomName, identity)
}

// EndSpace ends a Space and stops all egress
func (s *SpacesService) EndSpace(ctx context.Context, roomName string) error {
	// Stop all active egress
	egresses, err := s.egressService.ListActiveEgress(ctx, roomName)
	if err == nil {
		for _, eg := range egresses {
			s.egressService.StopEgress(ctx, eg.EgressId)
		}
	}

	// Delete the room
	return s.roomService.DeleteRoom(ctx, roomName)
}

// GetSpaceInfo returns information about a Space
func (s *SpacesService) GetSpaceInfo(ctx context.Context, roomName string) (*livekit.Room, error) {
	return s.roomService.GetRoom(ctx, roomName)
}

// ListSpaceParticipants returns all participants in a Space
func (s *SpacesService) ListSpaceParticipants(ctx context.Context, roomName string) ([]*livekit.ParticipantInfo, error) {
	return s.roomService.ListParticipants(ctx, roomName)
}
