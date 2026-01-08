package services

import (
	"context"
	"fmt"

	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

type EgressService struct {
	client      *lksdk.EgressClient
	recordingPath string
}

func NewEgressService(hostURL, apiKey, apiSecret, recordingPath string) *EgressService {
	return &EgressService{
		client:      lksdk.NewEgressClient(hostURL, apiKey, apiSecret),
		recordingPath: recordingPath,
	}
}

// StartAudioOnlyHLS starts HLS egress for audio-only content (Spaces)
func (e *EgressService) StartAudioOnlyHLS(ctx context.Context, roomName string) (*livekit.EgressInfo, error) {
	return e.client.StartRoomCompositeEgress(ctx, &livekit.RoomCompositeEgressRequest{
		RoomName:  roomName,
		Layout:    "speaker",
		AudioOnly: true,
		SegmentOutputs: []*livekit.SegmentedFileOutput{
			{
				FilenamePrefix:   fmt.Sprintf("%s/spaces/%s/{time}", e.recordingPath, roomName),
				PlaylistName:     "playlist.m3u8",
				LivePlaylistName: "live.m3u8",
				SegmentDuration:  4,
				FilenameSuffix:   livekit.SegmentedFileSuffix_INDEX,
			},
		},
	})
}

// StartVideoHLS starts HLS egress for video content (Livestreaming)
func (e *EgressService) StartVideoHLS(ctx context.Context, roomName string) (*livekit.EgressInfo, error) {
	return e.client.StartRoomCompositeEgress(ctx, &livekit.RoomCompositeEgressRequest{
		RoomName: roomName,
		Layout:   "speaker",
		SegmentOutputs: []*livekit.SegmentedFileOutput{
			{
				FilenamePrefix:   fmt.Sprintf("%s/streams/%s/{time}", e.recordingPath, roomName),
				PlaylistName:     "playlist.m3u8",
				LivePlaylistName: "live.m3u8",
				SegmentDuration:  6,
				FilenameSuffix:   livekit.SegmentedFileSuffix_INDEX,
			},
		},
	})
}

// StartRecording starts MP4 recording of a room
func (e *EgressService) StartRecording(ctx context.Context, roomName string) (*livekit.EgressInfo, error) {
	return e.client.StartRoomCompositeEgress(ctx, &livekit.RoomCompositeEgressRequest{
		RoomName: roomName,
		Layout:   "grid",
		FileOutputs: []*livekit.EncodedFileOutput{
			{
				FileType: livekit.EncodedFileType_MP4,
				Filepath: fmt.Sprintf("%s/recordings/%s/{room_name}-{time}.mp4", e.recordingPath, roomName),
			},
		},
	})
}

// StopEgress stops an active egress
func (e *EgressService) StopEgress(ctx context.Context, egressID string) (*livekit.EgressInfo, error) {
	return e.client.StopEgress(ctx, &livekit.StopEgressRequest{
		EgressId: egressID,
	})
}

// ListActiveEgress lists all active egress jobs for a room
func (e *EgressService) ListActiveEgress(ctx context.Context, roomName string) ([]*livekit.EgressInfo, error) {
	res, err := e.client.ListEgress(ctx, &livekit.ListEgressRequest{
		RoomName: roomName,
		Active:   true,
	})
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

// GetEgress gets info about a specific egress
func (e *EgressService) GetEgress(ctx context.Context, egressID string) (*livekit.EgressInfo, error) {
	res, err := e.client.ListEgress(ctx, &livekit.ListEgressRequest{
		EgressId: egressID,
	})
	if err != nil {
		return nil, err
	}
	if len(res.Items) == 0 {
		return nil, nil
	}
	return res.Items[0], nil
}

// GetSpaceHLSPath returns the expected HLS playlist path for a space
func (e *EgressService) GetSpaceHLSPath(roomName string) string {
	return fmt.Sprintf("recordings/spaces/%s/live.m3u8", roomName)
}

// GetStreamHLSPath returns the expected HLS playlist path for a stream
func (e *EgressService) GetStreamHLSPath(roomName string) string {
	return fmt.Sprintf("recordings/streams/%s/live.m3u8", roomName)
}
