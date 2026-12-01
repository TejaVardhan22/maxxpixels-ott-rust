package notification

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

type FCMClient struct {
	mu     sync.RWMutex
	client *messaging.Client
}

func NewFCMClient(credentialsPath string) *FCMClient {
	c := &FCMClient{}
	if credentialsPath == "" {
		log.Println("[fcm] FIREBASE_CREDENTIALS_PATH not set; push disabled")
		return c
	}
	if _, err := os.Stat(credentialsPath); err != nil {
		log.Printf("[fcm] credentials file not found: %s (%v); push disabled", credentialsPath, err)
		return c
	}
	app, err := firebase.NewApp(context.Background(), nil, option.WithCredentialsFile(credentialsPath))
	if err != nil {
		log.Printf("[fcm] init failed: %v", err)
		return c
	}
	mc, err := app.Messaging(context.Background())
	if err != nil {
		log.Printf("[fcm] messaging init failed: %v", err)
		return c
	}
	c.client = mc
	log.Printf("[fcm] initialized with %s", credentialsPath)
	return c
}

func (c *FCMClient) Enabled() bool { c.mu.RLock(); defer c.mu.RUnlock(); return c.client != nil }

func (c *FCMClient) SendToToken(ctx context.Context, token, title, body, imageURL string, data map[string]string) (string, error) {
	c.mu.RLock(); client := c.client; c.mu.RUnlock()
	if client == nil { return "", fmt.Errorf("fcm not configured") }
	msg := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{Title: title, Body: body, ImageURL: imageURL},
		Data: data,
		Android: &messaging.AndroidConfig{Priority: "high"},
		APNS: &messaging.APNSConfig{Headers: map[string]string{"apns-priority":"10"}},
	}
	return client.Send(ctx, msg)
}

func (c *FCMClient) SendToTopic(ctx context.Context, topic, title, body, imageURL string, data map[string]string) (string, error) {
	c.mu.RLock(); client := c.client; c.mu.RUnlock()
	if client == nil { return "", fmt.Errorf("fcm not configured") }
	msg := &messaging.Message{
		Topic: topic,
		Notification: &messaging.Notification{Title: title, Body: body, ImageURL: imageURL},
		Data: data,
		Android: &messaging.AndroidConfig{Priority: "high"},
		APNS: &messaging.APNSConfig{Headers: map[string]string{"apns-priority":"10"}},
	}
	return client.Send(ctx, msg)
}
