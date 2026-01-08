package models

// TokenRequest represents a request to generate a participant token
type TokenRequest struct {
	Room     string `json:"room" binding:"required"`
	Identity string `json:"identity" binding:"required"`
	Name     string `json:"name"`
	Role     string `json:"role" binding:"required"` // host, speaker, listener, broadcaster, participant
}

// TokenResponse contains the generated JWT token
type TokenResponse struct {
	Token string `json:"token"`
}

// RoomRequest represents a request to create a room
type CreateRoomRequest struct {
	Name            string `json:"name" binding:"required"`
	Type            string `json:"type" binding:"required"` // space, stream, av-call
	MaxParticipants uint32 `json:"maxParticipants,omitempty"`
}

// RoomResponse represents room information
type RoomResponse struct {
	Name            string `json:"name"`
	SID             string `json:"sid"`
	NumParticipants uint32 `json:"numParticipants"`
	MaxParticipants uint32 `json:"maxParticipants"`
	CreatedAt       int64  `json:"createdAt"`
	Metadata        string `json:"metadata,omitempty"`
}

// ParticipantResponse represents participant information
type ParticipantResponse struct {
	Identity   string `json:"identity"`
	SID        string `json:"sid"`
	Name       string `json:"name"`
	State      string `json:"state"`
	Metadata   string `json:"metadata,omitempty"`
	JoinedAt   int64  `json:"joinedAt"`
	Permission string `json:"permission"`
}

// SpaceCreateRequest represents a request to create a Twitter-style Space
type SpaceCreateRequest struct {
	Name         string `json:"name" binding:"required"`
	HostIdentity string `json:"hostIdentity" binding:"required"`
	HostName     string `json:"hostName"`
}

// SpaceCreateResponse contains the space info and host token
type SpaceCreateResponse struct {
	Room      RoomResponse `json:"room"`
	HostToken string       `json:"hostToken"`
	EgressID  string       `json:"egressId,omitempty"`
}

// SpaceJoinRequest represents a request to join a Space
type SpaceJoinRequest struct {
	Identity string `json:"identity" binding:"required"`
	Name     string `json:"name"`
	Role     string `json:"role" binding:"required"` // speaker or listener
}

// SpaceJoinResponse contains either a WebRTC token or HLS URL
type SpaceJoinResponse struct {
	Type        string `json:"type"` // webrtc or hls
	Token       string `json:"token,omitempty"`
	WSEndpoint  string `json:"wsEndpoint,omitempty"`
	HLSEndpoint string `json:"hlsEndpoint,omitempty"`
}

// PromoteDemoteRequest represents a request to promote/demote a participant
type PromoteDemoteRequest struct {
	Identity string `json:"identity" binding:"required"`
}

// StreamCreateRequest represents a request to create a livestream
type StreamCreateRequest struct {
	Name               string `json:"name" binding:"required"`
	BroadcasterIdentity string `json:"broadcasterIdentity" binding:"required"`
	BroadcasterName    string `json:"broadcasterName"`
}

// StreamCreateResponse contains the stream info and broadcaster token
type StreamCreateResponse struct {
	Room             RoomResponse `json:"room"`
	BroadcasterToken string       `json:"broadcasterToken"`
	EgressID         string       `json:"egressId,omitempty"`
}

// StreamHLSResponse contains the HLS playback URL
type StreamHLSResponse struct {
	HLSEndpoint string `json:"hlsEndpoint"`
	EgressID    string `json:"egressId"`
}

// AVCallCreateRequest represents a request to create an AV call
type AVCallCreateRequest struct {
	Name string `json:"name" binding:"required"`
	Mode string `json:"mode" binding:"required"` // audio or video
}

// AVCallCreateResponse contains the call room info
type AVCallCreateResponse struct {
	Room RoomResponse `json:"room"`
	Mode string       `json:"mode"`
}

// AVCallJoinRequest represents a request to join an AV call
type AVCallJoinRequest struct {
	Identity string `json:"identity" binding:"required"`
	Name     string `json:"name"`
}

// AVCallJoinResponse contains the WebRTC token for joining
type AVCallJoinResponse struct {
	Token      string `json:"token"`
	WSEndpoint string `json:"wsEndpoint"`
	Mode       string `json:"mode"`
}

// EgressInfo represents egress status
type EgressInfo struct {
	EgressID string `json:"egressId"`
	Status   string `json:"status"`
	RoomName string `json:"roomName"`
}

// ErrorResponse represents an API error
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
