package middleware

import (
	structs "app/struct"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type UserThrottler struct {
	mu              sync.RWMutex
	attempts        map[string]*UserAttempts
	maxAttempts     int
	windowDuration  time.Duration
	lockDuration    time.Duration
	cleanupInterval time.Duration
}

type UserAttempts struct {
	count        int
	firstAttempt time.Time
	lockedUntil  time.Time
}

// NewUserThrottler creates a new throttler with specified parameters
func NewUserThrottler(maxAttempts int, windowDuration, lockDuration time.Duration) *UserThrottler {
	throttler := &UserThrottler{
		attempts:        make(map[string]*UserAttempts),
		maxAttempts:     maxAttempts,
		windowDuration:  windowDuration,
		lockDuration:    lockDuration,
		cleanupInterval: time.Hour, // Clean up old entries every hour
	}

	// Start cleanup goroutine
	go throttler.cleanup()

	return throttler
}

// IsLocked checks if a user is currently locked out
func (t *UserThrottler) IsLocked(userID string) (bool, time.Time) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if attempt, exists := t.attempts[userID]; exists {
		if time.Now().Before(attempt.lockedUntil) {
			return true, attempt.lockedUntil
		}
	}
	return false, time.Time{}
}

// RecordAttempt records an attempt and returns whether the user should be locked
func (t *UserThrottler) RecordAttempt(userID string) (bool, time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()

	// Check if user exists in attempts map
	attempt, exists := t.attempts[userID]
	if !exists {
		t.attempts[userID] = &UserAttempts{
			count:        1,
			firstAttempt: now,
		}
		return false, time.Time{}
	}

	// If user is currently locked, return locked status
	if now.Before(attempt.lockedUntil) {
		return true, attempt.lockedUntil
	}

	// Reset attempts if window duration has passed
	if now.Sub(attempt.firstAttempt) > t.windowDuration {
		attempt.count = 1
		attempt.firstAttempt = now
		return false, time.Time{}
	}

	// Increment attempt count
	attempt.count++

	// Check if should lock
	if attempt.count >= t.maxAttempts {
		attempt.lockedUntil = now.Add(t.lockDuration)
		return true, attempt.lockedUntil
	}

	return false, time.Time{}
}

// Unlock forcefully unlocks a user
func (t *UserThrottler) Unlock(userID string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if attempt, exists := t.attempts[userID]; exists {
		attempt.lockedUntil = time.Time{}
		attempt.count = 0
		attempt.firstAttempt = time.Time{}
	}
}

// cleanup periodically removes old entries
func (t *UserThrottler) cleanup() {
	ticker := time.NewTicker(t.cleanupInterval)
	for range ticker.C {
		t.mu.Lock()
		now := time.Now()
		for userID, attempt := range t.attempts {
			// Remove entries that are past lock duration and window duration
			if now.Sub(attempt.firstAttempt) > t.windowDuration &&
				now.After(attempt.lockedUntil) {
				delete(t.attempts, userID)
			}
		}
		t.mu.Unlock()
	}
}

// Create a global throttler instance
var throttler = NewUserThrottler(
	5,              // Max 5 attempts
	time.Minute,    // Within 1 minute window
	time.Minute*15, // Lock for 15 minutes
)

// Update the rateLimitMiddleware to use mux.MiddlewareFunc instead of http.HandlerFunc
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get user ID from context/session/token
		userID, ok := r.Context().Value("username").(string)
		if !ok || userID == "" {
			log.Println("Authentication failed: missing username in context")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
			return
		}
		log.Printf("Processing request for user: %s", userID)

		// Check if user is locked
		if locked, until := throttler.IsLocked(userID); locked {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":        "Account temporarily locked",
				"locked_until": until,
			})
			return
		}

		// Record the attempt
		if locked, until := throttler.RecordAttempt(userID); locked {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":        "Too many attempts. Account locked",
				"locked_until": until,
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
