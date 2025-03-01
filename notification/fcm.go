package notification

import (
	"context"
	"encoding/json"
	"fmt"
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
	var FirebaseAuth = os.Getenv("FIREBASE_AUTH")

	if FirebaseAuth == "" {
		return nil, fmt.Errorf("FIREBASE_AUTH environment variable is not set")
	}

	var credentialsJSON map[string]interface{}

	// Parse the JSON string from environment variable
	if err := json.Unmarshal([]byte(FirebaseAuth), &credentialsJSON); err != nil {
		return nil, fmt.Errorf("error parsing FIREBASE_AUTH JSON: %v", err)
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

	// Convert back to JSON bytes
	credentialsBytes, err := json.Marshal(credentialsJSON)
	if err != nil {
		return nil, fmt.Errorf("error encoding Firebase credentials: %v", err)
	}

	// Create the app with the credentials and config
	opt := option.WithCredentialsJSON(credentialsBytes) // Using WithCredentialsJSON instead of WithCredentialsFile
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

	// Send the message
	res, err := f.client.Send(context.Background(), message)
	if err != nil {
		return "", fmt.Errorf("error sending message: %v", err)
	}

	return res, nil // res is the message ID
}

func (f *FCMClient) Pushotification(token string, title, body string, data map[string]string) (string, error) {
	message := &messaging.Message{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data:  data,
		Token: token,
	}

	res, err := f.client.Send(context.Background(), message)
	if err != nil {
		return "", fmt.Errorf("error sending message: %v", err)
	}
	return res, nil // res is the message ID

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
