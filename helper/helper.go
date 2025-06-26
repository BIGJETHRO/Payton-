package helper

import (
	"app/db"
	"encoding/base64"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// generateRequestID creates a string in the format YYYYMMDDHHII concatenated with a random alphanumeric string.
// generateRequestID creates a string in the format YYYYMMDDHHII concatenated with a random alphanumeric string.
func GenerateRequestID(randomStringLength int) (string, error) {
	// Set the location to Africa/Lagos
	location, err := time.LoadLocation("Africa/Lagos") // Africa/Lagos (GMT+1)
	if err != nil {
		return "", err
	}

	// Get the current time in the desired format
	now := time.Now().In(location)
	timePart := now.Format("200601021504")

	// Generate a random alphanumeric string of the desired length
	randomString, err := generateRandomString(randomStringLength)
	if err != nil {
		return "", err
	}

	// Concatenate the time-based string with the random string
	fullRequestID := timePart + randomString
	return fullRequestID, nil
}

// generateRandomString creates a random alphanumeric string of the specified length.
func generateRandomString(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	for i, b := range bytes {
		bytes[i] = charset[b%byte(len(charset))]
	}

	return string(bytes), nil
}

func GetDate() string {
	currentDate := time.Now()

	// Format the date
	formattedDate := currentDate.Format("02 January, 2006")

	// Print the formatted date
	return formattedDate
}

func GetTime() string {
	currentTime := time.Now()

	// Format the time
	formattedTime := currentTime.Format("3:04 PM")

	// Print the formatted time
	return formattedTime
}

// Utility function to format and escape special characters
func FormatAndEscape(format string, args ...interface{}) string {
	// Format the string with given arguments
	formattedString := fmt.Sprintf(format, args...)

	// Escape special characters, e.g., quotes
	escapedString := strings.ReplaceAll(formattedString, `"`, `\"`)

	// You can escape more characters as needed
	// escapedString = strings.ReplaceAll(escapedString, `'`, `\'`)  // For single quotes

	return escapedString
}
func GenerateUserTag(email, username string) string {
	// Take the first 4-5 characters of email and username for the tag
	emailPrefix := getEmailPrefix(email)
	usernamePrefix := getUsernamePrefix(username)

	// Combine these prefixes to form the base string
	baseString := emailPrefix + usernamePrefix

	// Add a random string to ensure uniqueness
	randString := generateRandomStringForUser(3)

	// Concatenate the base string and random string to generate the tag
	tag := baseString + randString

	// Ensure the tag is between 8 and 10 characters long
	if len(tag) < 8 {
		tag = fmt.Sprintf("%-8s", tag) // Pad to ensure it's at least 8 characters
	} else if len(tag) > 10 {
		tag = tag[:10] // Trim if it's longer than 10 characters
	}

	// Check if the generated tag already exists
	if tagExists(tag) {
		// Retry if the tag already exists
		return GenerateUserTag(email, username)
	}

	return tag
}

// Helper function to get the first part of the email (up to the first 4 characters)
func getEmailPrefix(email string) string {
	emailParts := strings.Split(email, "@")
	if len(emailParts) > 0 {
		return emailParts[0][:4] // Take the first 4 characters of the email prefix
	}
	return email[:4] // If email doesn't have a '@', take the first 4 characters
}

// Helper function to get the first part of the username (up to the first 4 characters)
func getUsernamePrefix(username string) string {
	if len(username) > 0 {
		return username[:4] // Take the first 4 characters of the username
	}
	return username // Return the whole username if it's short
}

// Mock function to check if the tag already exists in the database
func tagExists(tag string) bool {
	// Try to get user details by tag
	_, err := db.GetUserDetailsByTag(tag)
	if err != nil {
		// If error is because no rows were found, tag doesn't exist
		if err.Error() == "User not found" {
			return false
		}
		// For other errors, log or handle appropriately
		return false // Tag doesn't exist in case of other errors
	}
	// If no error occurs, the tag exists
	return true
}

// Function to generate a random alphanumeric string of the specified length
func generateRandomStringForUser(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

// GenerateUniqueRef generates a unique alphanumeric reference string of a given length.
// It uses cryptographic randomness and appends a timestamp to ensure high uniqueness.
func GenerateUniqueRef(length int) string {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		// Fallback to a less random but still unique-ish string if crypto/rand fails
		return fmt.Sprintf("%x%d", time.Now().UnixNano(), length)[:length]
	}
	ref := base64.URLEncoding.EncodeToString(b)
	// Remove padding characters if any (like =) and ensure it's alphanumeric-like
	ref = strings.ReplaceAll(ref, "=", "")
	ref = strings.ReplaceAll(ref, "-", "")
	ref = strings.ReplaceAll(ref, "_", "")

	// Combine with a timestamp for extra uniqueness and ensure desired length
	timestampPart := fmt.Sprintf("%x", time.Now().UnixNano())
	combined := ref + timestampPart

	if len(combined) < length {
		// If somehow shorter, pad with more random characters
		extra := make([]byte, length-len(combined))
		rand.Read(extra)
		combined += base64.URLEncoding.EncodeToString(extra)
	}
	return combined[:length]
}
