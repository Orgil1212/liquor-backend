package utils

import (
	"fmt"
	"math/rand"
	"time"
)

// Баталгаажуулах код үүсгэх функц
func GenerateVerificationCode() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000)) // 000000 - 999999
}
