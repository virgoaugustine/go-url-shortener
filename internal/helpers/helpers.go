package helpers

import (
	"crypto/rand"
	"fmt"

	"github.com/virgoaugustine/go-url-shortener/internal/store"
)

func GenerateUUID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func GenerateShortURL(url string) *store.URLRecord {

	return &store.URLRecord{
		Key: GenerateUUID(8),
		Url: url,
	}
}
