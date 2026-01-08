package services

import (
	"time"

	"github.com/livekit/protocol/auth"
)

type TokenService struct {
	apiKey    string
	apiSecret string
}

func NewTokenService(apiKey, apiSecret string) *TokenService {
	return &TokenService{
		apiKey:    apiKey,
		apiSecret: apiSecret,
	}
}

func boolPtr(b bool) *bool {
	return &b
}

// CreateSpaceHostToken creates a token for a Space host with full audio publishing and room admin
func (s *TokenService) CreateSpaceHostToken(roomName, identity, name string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:          true,
		Room:              roomName,
		RoomAdmin:         true,
		CanPublish:        boolPtr(true),
		CanSubscribe:      boolPtr(true),
		CanPublishData:    boolPtr(true),
		CanPublishSources: []string{"microphone"},
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetName(name).
		SetMetadata(`{"role":"host"}`).
		SetValidFor(4 * time.Hour)

	return at.ToJWT()
}

// CreateSpaceSpeakerToken creates a token for a Space speaker with audio publishing
func (s *TokenService) CreateSpaceSpeakerToken(roomName, identity, name string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:          true,
		Room:              roomName,
		CanPublish:        boolPtr(true),
		CanSubscribe:      boolPtr(true),
		CanPublishData:    boolPtr(true),
		CanPublishSources: []string{"microphone"},
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetName(name).
		SetMetadata(`{"role":"speaker"}`).
		SetValidFor(4 * time.Hour)

	return at.ToJWT()
}

// CreateSpaceListenerToken creates a token for a Space listener (subscribe-only)
func (s *TokenService) CreateSpaceListenerToken(roomName, identity, name string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:       true,
		Room:           roomName,
		CanPublish:     boolPtr(false),
		CanSubscribe:   boolPtr(true),
		CanPublishData: boolPtr(true), // Allow reactions/emoji
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetName(name).
		SetMetadata(`{"role":"listener"}`).
		SetValidFor(4 * time.Hour)

	return at.ToJWT()
}

// CreateBroadcasterToken creates a token for a livestream broadcaster
func (s *TokenService) CreateBroadcasterToken(roomName, identity, name string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:          true,
		Room:              roomName,
		RoomAdmin:         true,
		CanPublish:        boolPtr(true),
		CanSubscribe:      boolPtr(false),
		CanPublishData:    boolPtr(true),
		CanPublishSources: []string{"microphone", "camera", "screen_share"},
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetName(name).
		SetMetadata(`{"role":"broadcaster"}`).
		SetValidFor(6 * time.Hour)

	return at.ToJWT()
}

// CreateAVCallAudioToken creates a token for audio-only AV call
func (s *TokenService) CreateAVCallAudioToken(roomName, identity, name string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:          true,
		Room:              roomName,
		CanPublish:        boolPtr(true),
		CanSubscribe:      boolPtr(true),
		CanPublishData:    boolPtr(true),
		CanPublishSources: []string{"microphone"},
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetName(name).
		SetMetadata(`{"role":"participant","mode":"audio"}`).
		SetValidFor(2 * time.Hour)

	return at.ToJWT()
}

// CreateAVCallVideoToken creates a token for full AV call with video and screenshare
func (s *TokenService) CreateAVCallVideoToken(roomName, identity, name string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:          true,
		Room:              roomName,
		CanPublish:        boolPtr(true),
		CanSubscribe:      boolPtr(true),
		CanPublishData:    boolPtr(true),
		CanPublishSources: []string{"microphone", "camera", "screen_share"},
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetName(name).
		SetMetadata(`{"role":"participant","mode":"video"}`).
		SetValidFor(2 * time.Hour)

	return at.ToJWT()
}

// CreateRecorderToken creates a hidden recorder token for server-side recording
func (s *TokenService) CreateRecorderToken(roomName string) (string, error) {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:     true,
		Room:         roomName,
		CanPublish:   boolPtr(false),
		CanSubscribe: boolPtr(true),
		Hidden:       true,
		Recorder:     true,
	}

	at.AddGrant(grant).
		SetIdentity("recorder-bot").
		SetValidFor(8 * time.Hour)

	return at.ToJWT()
}
