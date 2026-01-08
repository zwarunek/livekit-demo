# LiveKit WebRTC Backend

Self-hosted LiveKit backend for X/Twitter-style live features:
- **Spaces**: Audio-only rooms with WebRTC for hosts/speakers, HLS for large audiences
- **Livestreaming**: WebRTC ingest, HLS distribution to viewers
- **AV Calling**: Full WebRTC - audio-only mode OR video+screenshare mode

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)

## Quick Start

### 1. Start Infrastructure

```bash
cd livekit-backend
docker-compose up -d
```

This starts:
- **Redis** on port 6379
- **LiveKit Server** on port 7880 (HTTP/WS), 7881 (TCP), 50000-50100 (UDP)
- **LiveKit Egress** for HLS/recording

### 2. Install Go Dependencies

```bash
go mod tidy
```

### 3. Run the Backend

```bash
go run cmd/server/main.go
```

Server starts on `http://localhost:8080`

## API Endpoints

### Token Generation
```bash
POST /api/token
{
  "room": "room-name",
  "identity": "user-id",
  "name": "User Name",
  "role": "host|speaker|listener|broadcaster|participant-audio|participant-video"
}
```

### Spaces (Audio Rooms)

```bash
# Create a space
POST /api/spaces
{
  "name": "my-space",
  "hostIdentity": "host-user-id",
  "hostName": "Host Name"
}

# Join a space
POST /api/spaces/:name/join
{
  "identity": "user-id",
  "name": "User Name",
  "role": "speaker|listener"
}

# Promote listener to speaker
POST /api/spaces/:name/promote
{ "identity": "user-id" }

# Demote speaker to listener
POST /api/spaces/:name/demote
{ "identity": "user-id" }

# End space
DELETE /api/spaces/:name
```

### Livestreaming

```bash
# Create a stream
POST /api/streams
{
  "name": "my-stream",
  "broadcasterIdentity": "broadcaster-id",
  "broadcasterName": "Broadcaster Name"
}

# Get HLS URL
GET /api/streams/:name/hls

# End stream
DELETE /api/streams/:name
```

### AV Calling

```bash
# Create a call
POST /api/av-calls
{
  "name": "my-call",
  "mode": "audio|video"
}

# Join a call
POST /api/av-calls/:name/join
{
  "identity": "user-id",
  "name": "User Name"
}

# End call
DELETE /api/av-calls/:name
```

### Room Management

```bash
GET /api/rooms                    # List all rooms
GET /api/rooms/:name              # Get room info
DELETE /api/rooms/:name           # Delete room
GET /api/rooms/:name/participants # List participants
```

## Configuration

Environment variables (or `.env` file):

```
LIVEKIT_URL=ws://localhost:7880
LIVEKIT_API_KEY=devkey
LIVEKIT_API_SECRET=devsecret123456789012345678901234
PORT=8080
```

## Testing with LiveKit Meet

1. Create a room/space via API
2. Get a token via `/api/token`
3. Open https://meet.livekit.io
4. Enter your LiveKit URL: `ws://localhost:7880`
5. Enter the token
6. Connect!

## Project Structure

```
livekit-backend/
├── docker-compose.yml      # LiveKit + Redis + Egress
├── livekit.yaml            # LiveKit server config
├── egress-config.yaml      # Egress service config
├── cmd/server/main.go      # Entry point
├── internal/
│   ├── config/             # Configuration
│   ├── handlers/           # HTTP handlers
│   ├── models/             # Request/response types
│   ├── server/             # Server setup
│   └── services/           # Business logic
└── recordings/             # HLS/recording output
```

## Docker Services

| Service | Ports | Description |
|---------|-------|-------------|
| redis | 6379 | Message queue for LiveKit |
| livekit-server | 7880, 7881, 50000-50100/udp | WebRTC SFU |
| egress | - | HLS/recording service |

## Troubleshooting

### "Connection refused" to LiveKit
- Ensure Docker containers are running: `docker-compose ps`
- Check logs: `docker-compose logs livekit-server`

### Egress not working
- Check egress logs: `docker-compose logs egress`
- Ensure `recordings/` directory exists and is writable
- Verify Redis is running

### WebRTC connection issues
- For external access, update `node_ip` in `livekit.yaml` to your machine's IP
- Ensure UDP ports 50000-50100 are accessible
