package helpers

import (
	"github.com/virgoaugustine/go-url-shortener/internal/store"
)

func GenerateShortURL(url string) *store.URLRecord {

	return &store.URLRecord{
		Key: GenerateUUID(8),
		Url: url,
	}
}
