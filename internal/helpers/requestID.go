package helpers

import (
	"crypto/rand"
	"fmt"
)

func GenerateUUID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
