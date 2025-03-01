package notification

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/messaging"
	"google.golang.org/api/option"
)

// FCMClient represents a Firebase Cloud Messaging client
type FCMClient struct {
	client *messaging.Client
}

// NewFCMClient creates a new Firebase Cloud Messaging client

func NewFCMClient() (*FCMClient, error) {
	var firebaseAuthBase64 = os.Getenv("FIREBASE_AUTH_BASE64")
	if firebaseAuthBase64 == "" {
		return nil, fmt.Errorf("FIREBASE_AUTH_BASE64 environment variable is not set")
	}

	// Decode the base64 string to bytes
	firebaseAuthBytes, err := base64.StdEncoding.DecodeString(firebaseAuthBase64)
	if err != nil {
		return nil, fmt.Errorf("error decoding base64 FIREBASE_AUTH_BASE64: %v", err)
	}

	var credentialsJSON map[string]interface{}
	// Parse the decoded JSON
	if err := json.Unmarshal(firebaseAuthBytes, &credentialsJSON); err != nil {
		return nil, fmt.Errorf("error parsing Firebase credentials JSON: %v", err)
	}

	// Check for project_id
	projectID, ok := credentialsJSON["project_id"].(string)
	if !ok || projectID == "" {
		return nil, fmt.Errorf("project_id is missing or invalid in Firebase credentials")
	}

	// Create a Firebase config with the project ID
	config := &firebase.Config{
		ProjectID: projectID,
	}

	// Use the decoded credentials bytes directly
	opt := option.WithCredentialsJSON(firebaseAuthBytes)

	// Create the app with the credentials and config
	app, err := firebase.NewApp(context.Background(), config, opt)
	if err != nil {
		return nil, fmt.Errorf("error initializing app: %v", err)
	}

	client, err := app.Messaging(context.Background())
	if err != nil {
		return nil, fmt.Errorf("error initializing messaging client: %v", err)
	}

	return &FCMClient{client: client}, nil
}

// SendNotification sends a notification to a specific device token
func (f *FCMClient) SendNotification(token string, title, body string, data map[string]string) (string, error) {
	message := &messaging.Message{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data:  data,
		Token: token,
	}

	// Log the message being sent
	messageJSON, _ := json.Marshal(message)
	log.Printf("Attempting to send FCM notification: %s", string(messageJSON))
	log.Printf("Token length: %d, Token preview: %s...", len(token), token[:min(20, len(token))])

	// Send the message
	res, err := f.client.Send(context.Background(), message)
	if err != nil {
		log.Printf("FCM send error: %v", err)
		return "", fmt.Errorf("error sending message: %v", err)
	}

	// Log successful response
	log.Printf("FCM notification sent successfully, message ID: %s", res)

	return res, nil // res is the message ID
}

// Helper function to prevent index out of range errors
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SendMulticastNotification sends a notification to multiple device tokens
func (f *FCMClient) SendMulticastNotification(tokens []string, title, body string, data map[string]string) (*messaging.BatchResponse, error) {
	message := &messaging.MulticastMessage{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data:   data,
		Tokens: tokens,
	}

	// Send the multicast message
	res, err := f.client.SendMulticast(context.Background(), message)
	if err != nil {
		return nil, fmt.Errorf("error sending multicast message: %v", err)
	}

	return res, nil
}
