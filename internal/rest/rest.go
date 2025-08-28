package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/virgoaugustine/go-url-shortener/internal/apierrors"
	"github.com/virgoaugustine/go-url-shortener/internal/helpers"
	"github.com/virgoaugustine/go-url-shortener/internal/store"
)

type Handler struct {
	logger *slog.Logger
	store  store.Storer
}
type APIFunc func(w http.ResponseWriter, r *http.Request) error

type ResponseCatcher struct {
	http.ResponseWriter
	Status int
}

func (rc *ResponseCatcher) WriteHeader(code int) {
	rc.Status = code
	rc.ResponseWriter.WriteHeader(code)
}

func NewHandler(l *slog.Logger, s store.Storer) *Handler {
	return &Handler{logger: l, store: s}
}

func (h *Handler) Hello(w http.ResponseWriter, r *http.Request) error {
	if r.Method == http.MethodGet {
		fmt.Fprintf(w, fmt.Sprintf("%v", h.store.ShowAll()))
		return nil
	}
	return apierrors.NewAPIError(400, "Invalid request method", nil)
}

func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return apierrors.NewAPIError(http.StatusMethodNotAllowed, "Method Not Allowed", nil)
	}
	contentType := r.Header.Get("Content-Type")
	var longURL string
	switch contentType {
	case "application/json":
		var payload struct {
			URL string `json:"url"`
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			return apierrors.NewAPIError(http.StatusBadRequest, "Invalid data passed", err)
		}
		longURL = payload.URL
	case "application/x-www-form-urlencoded":
		if err := r.ParseForm(); err != nil {
			return apierrors.NewAPIError(http.StatusBadRequest, "Invalid data passed", err)
		}
		longURL = r.FormValue("url")
	default:
		return apierrors.NewAPIError(http.StatusBadRequest, fmt.Sprintf("Unsupported content type: %s", contentType), nil)
	}

	if longURL == "" {
		return apierrors.NewAPIError(http.StatusBadRequest, "URL cannot be empty", nil)
	}
	res := helpers.GenerateShortURL(longURL)
	err := h.store.Add(*res)
	if err != nil {
		return apierrors.NewAPIError(http.StatusInternalServerError, "Error generating short URL", err)
	}
	WriteJSON(w, http.StatusCreated, res.String())
	h.logger.Info(fmt.Sprintf("short url %s created for %s", res.String(), longURL))
	return nil
}

func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) error {
	key := r.URL.Path[1:]
	originalURL := h.store.Get(key)
	if originalURL == "" {
		w.WriteHeader(http.StatusNotFound)
		h.logger.Error("Could not find URL", "key", key, "statusCode", http.StatusNotFound)
		return apierrors.NewAPIError(http.StatusNotFound, "could not find URL", nil)

	}
	http.Redirect(w, r, originalURL, http.StatusFound)
	return nil
}

func Make(f APIFunc, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rc := &ResponseCatcher{ResponseWriter: w, Status: http.StatusOK}
		start := time.Now()
		err := f(rc, r)
		if err != nil {
			var apiErr *apierrors.APIError
			statusCode := http.StatusInternalServerError
			if errors.As(err, &apiErr) {
				statusCode = apiErr.Code
				WriteJSON(w, apiErr.Code, apiErr)
			} else {
				WriteJSON(w, http.StatusInternalServerError, "Internal Server Error")
			}
			logger.Error("request failed",
				"X-Request-ID", r.Context().Value("requestID"),
				"method", r.Method,
				"path", r.URL.Path,
				"statusCode", statusCode,
				"error", err.Error(),
			)
		} else {
			logger.Info("request completed",
				"X-Request-ID", r.Context().Value("requestID"),
				"method", r.Method,
				"path", r.URL.Path,
				"statusCode", rc.Status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}
	}
}

func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}
