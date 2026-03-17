package helper

import (
	"crypto/rand"
	"fmt"
	"io"
)

// GenerateOTP produces a 6-digit random string
func GenerateOTP() string {
	var table = [...]byte{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}
	b := make([]byte, 6)
	n, err := io.ReadAtLeast(rand.Reader, b, 6)
	if n != 6 || err != nil {
		// Fallback if random fails
		return "123456"
	}
	for i := 0; i < len(b); i++ {
		b[i] = table[int(b[i])%len(table)]
	}
	return string(b)
}

// LogOTP prints OTP to console for development
func LogOTP(email, otp string) {
	fmt.Printf("\n[DEV] OTP for %s: %s\n\n", email, otp)
}
