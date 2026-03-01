package main

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sniptest/internal/config"
	"sniptest/internal/http/handler"
	"sniptest/internal/repo"
	"sniptest/internal/usecase"
)

func main() {
	// Load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.MongoURI)
	mongoClient, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ping MongoDB to verify connection
	if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	log.Println("✅ Connected to MongoDB successfully")

	// Ensure MongoDB disconnects on exit
	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	// Initialize dependencies with MongoDB
	db := mongoClient.Database(cfg.MongoDBName)
	snipRepo := repo.NewMongoSnipRepository(db, cfg.MongoCollection, cfg.DefaultTTLDays)
	snipUsecase := usecase.NewSnipUsecase(snipRepo, cfg.BaseURL, cfg.Timezone)
	snipHandler := handler.NewSnipHandler(snipUsecase)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName: "SnipTest v1.0",
	})
	// Apply CORS to API routes
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://snips.vorapons.online,https://vsnips.vercel.app,http://localhost:3001",
		AllowHeaders:     "Origin, Content-Type, Accept, api_key, Authorization, Cookie",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: true,
	}))
	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).SendString("Sniptest is working")
	})

	// Health check
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	// Snippet routes
	app.Post("/api/v1/snips", snipHandler.CreateSnip)
	app.Get("/s/:code", snipHandler.GetSnip)

	// Start server
	log.Println("🚀 Server listening on", cfg.ServerPort)
	log.Printf("📝 POST %s/api/v1/snips to create a snippet", cfg.BaseURL)
	log.Printf("🔍 GET  %s/s/{code} to view a snippet", cfg.BaseURL)
	log.Printf("💾 Using MongoDB: %s / %s", cfg.MongoDBName, cfg.MongoCollection)
	log.Printf("⏰ Default TTL: %d days", cfg.DefaultTTLDays)
	log.Printf("🌏 Timezone: %s", cfg.Timezone)
	
	if err := app.Listen(cfg.ServerPort); err != nil {
		log.Fatal(err)
	}
}