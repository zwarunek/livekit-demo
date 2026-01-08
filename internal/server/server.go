package server

import (
	"livekit-backend/internal/config"
	"livekit-backend/internal/handlers"
	"livekit-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router *gin.Engine
	config *config.Config
}

func New(cfg *config.Config) *Server {
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	return &Server{
		router: router,
		config: cfg,
	}
}

func (s *Server) SetupRoutes() {
	// Initialize services
	tokenService := services.NewTokenService(s.config.LiveKitAPIKey, s.config.LiveKitAPISecret)
	roomService := services.NewRoomService(s.config.LiveKitURL, s.config.LiveKitAPIKey, s.config.LiveKitAPISecret)
	egressService := services.NewEgressService(s.config.LiveKitURL, s.config.LiveKitAPIKey, s.config.LiveKitAPISecret, "/recordings")
	spacesService := services.NewSpacesService(tokenService, roomService, egressService, s.config.LiveKitURL, "http://localhost:8080")

	// Initialize handlers
	tokenHandler := handlers.NewTokenHandler(tokenService)
	roomHandler := handlers.NewRoomHandler(roomService)
	spacesHandler := handlers.NewSpacesHandler(spacesService)
	streamingHandler := handlers.NewStreamingHandler(roomService, tokenService, egressService, s.config.LiveKitURL, "http://localhost:8080")
	avCallingHandler := handlers.NewAVCallingHandler(roomService, tokenService, s.config.LiveKitURL)

	// API routes
	api := s.router.Group("/api")
	{
		// Token generation
		api.POST("/token", tokenHandler.GenerateToken)

		// Room management
		rooms := api.Group("/rooms")
		{
			rooms.GET("", roomHandler.ListRooms)
			rooms.GET("/:name", roomHandler.GetRoom)
			rooms.DELETE("/:name", roomHandler.DeleteRoom)
			rooms.GET("/:name/participants", roomHandler.ListParticipants)
		}

		// Spaces (Twitter-style audio rooms)
		spaces := api.Group("/spaces")
		{
			spaces.POST("", spacesHandler.CreateSpace)
			spaces.GET("/:name", spacesHandler.GetSpace)
			spaces.POST("/:name/join", spacesHandler.JoinSpace)
			spaces.POST("/:name/promote", spacesHandler.PromoteToSpeaker)
			spaces.POST("/:name/demote", spacesHandler.DemoteToListener)
			spaces.DELETE("/:name", spacesHandler.EndSpace)
			spaces.GET("/:name/participants", spacesHandler.ListSpaceParticipants)
		}

		// Livestreaming
		streams := api.Group("/streams")
		{
			streams.POST("", streamingHandler.CreateStream)
			streams.GET("/:name", streamingHandler.GetStream)
			streams.POST("/:name/broadcaster-token", streamingHandler.GetBroadcasterToken)
			streams.GET("/:name/hls", streamingHandler.GetHLS)
			streams.DELETE("/:name", streamingHandler.EndStream)
		}

		// AV Calling
		avCalls := api.Group("/av-calls")
		{
			avCalls.POST("", avCallingHandler.CreateCall)
			avCalls.GET("/:name", avCallingHandler.GetCall)
			avCalls.POST("/:name/join", avCallingHandler.JoinCall)
			avCalls.DELETE("/:name", avCallingHandler.EndCall)
			avCalls.GET("/:name/participants", avCallingHandler.ListCallParticipants)
		}
	}

	// Health check
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Serve HLS recordings
	s.router.Static("/recordings", "./recordings")
}

func (s *Server) Run() error {
	return s.router.Run(":" + s.config.Port)
}
