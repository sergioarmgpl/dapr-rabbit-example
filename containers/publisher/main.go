package main

import (
	"context"
	"log"
	"net/http"
	"os"

	dapr "github.com/dapr/go-sdk/client"
	"github.com/gin-gonic/gin"
)

type Message struct {
	Data string `json:"data"`
}

var (
	// Standard Dapr sidecar port is 3500, but your AppPort should likely be 8080
	AppPort    = getEnv("APP_PORT", "8080") 
	PubsubName = getEnv("PUBSUB_NAME", "mypubsub")
	TopicName  = getEnv("TOPIC_NAME", "mytopic")
	
	// Global client variable
	daprClient dapr.Client
)

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func publishHandler(c *gin.Context) {
	var message Message

	if err := c.ShouldBindJSON(&message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Received request to publish: %s\n", message.Data)

	// Use the global client via the helper function
	if err := PublishEvent(c.Request.Context(), message.Data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to publish message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "published",
		"message_data": message.Data,
	})
}

// PublishEvent now accepts a context and uses the global client
func PublishEvent(ctx context.Context, data string) error {
	err := daprClient.PublishEvent(ctx, PubsubName, TopicName, []byte(data))
	if err != nil {
		log.Printf("Error publishing to topic %s: %v\n", TopicName, err)
		return err
	}

	log.Printf("Successfully published to topic %s\n", TopicName)
	return nil
}

func main() {
	// 1. Initialize the global Dapr client
	var err error
	daprClient, err = dapr.NewClient()
	if err != nil {
		log.Fatalf("Could not connect to Dapr sidecar: %v", err)
	}
	// Note: In a long-running server, we don't 'defer daprClient.Close()' 
	// unless we are handling graceful shutdowns in main.

	// 2. Setup Gin
	router := gin.Default()
	gin.SetMode(gin.DebugMode)
	
	router.POST("/publish", publishHandler)

	log.Printf("Starting Publisher Service on port %s", AppPort)
	if err := router.Run(":" + AppPort); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}