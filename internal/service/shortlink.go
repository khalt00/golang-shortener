package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/khalt00/golang-shortener/internal/repository"
	"github.com/khalt00/golang-shortener/pkg/cache"
)

var ErrNotFound = errors.New("shortlink not found")
var ErrExpired = errors.New("shortlink has expired")

type CreateRequest struct {
	URL       string `json:"url" binding:"required,url"`
	ExpiresIn *int   `json:"expires_in"`
}

type CreateResponse struct {
	ID          string     `json:"id"`
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type ShortlinkService interface {
	Create(ctx context.Context, req CreateRequest) (*CreateResponse, error)
	Resolve(ctx context.Context, code string) (string, error)
}

type shortlinkService struct {
	repo    repository.ShortlinkRepository
	cache   *cache.Cache
	baseURL string
	log     *slog.Logger
}

func NewShortlinkService(
	repo repository.ShortlinkRepository,
	cache *cache.Cache,
	baseURL string,
	log *slog.Logger,
) ShortlinkService {
	return &shortlinkService{
		repo:    repo,
		cache:   cache,
		baseURL: baseURL,
		log:     log,
	}
}

func (s *shortlinkService) Create(ctx context.Context, req CreateRequest) (*CreateResponse, error) {
	if sl, ok := cache.Get[*repository.Shortlink](s.cache, urlCacheKey(req.URL)); ok {
		if !isExpired(sl) {
			s.log.Debug("create cache hit", "original_url", req.URL)
			return s.toResponse(sl), nil
		}
		s.cache.Delete(urlCacheKey(req.URL))
		s.cache.Delete(sl.ShortCode)
	}

	existing, err := s.repo.FindByOriginalURL(ctx, req.URL)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("lookup original url: %w", err)
	}
	if existing != nil && !isExpired(existing) {
		s.setCache(existing)
		return s.toResponse(existing), nil
	}

	id, err := generateID(16)
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}
	shortCode, err := generateID(6)
	if err != nil {
		return nil, fmt.Errorf("generate short code: %w", err)
	}

	now := time.Now().UTC()
	sl := &repository.Shortlink{
		ID:          id,
		ShortCode:   shortCode,
		OriginalURL: req.URL,
		CreatedAt:   now,
	}

	if req.ExpiresIn != nil && *req.ExpiresIn > 0 {
		t := now.Add(time.Duration(*req.ExpiresIn) * time.Second)
		sl.ExpiresAt = &t
	}

	if err = s.repo.Save(ctx, *sl); err != nil {
		return nil, fmt.Errorf("save shortlink: %w", err)
	}

	s.setCache(sl)
	s.log.Info("shortlink created", "short_code", shortCode, "original_url", req.URL)

	return s.toResponse(sl), nil
}

func (s *shortlinkService) Resolve(ctx context.Context, code string) (string, error) {
	if sl, ok := cache.Get[*repository.Shortlink](s.cache, code); ok {
		if isExpired(sl) {
			s.cache.Delete(code)
			s.cache.Delete(urlCacheKey(sl.OriginalURL))
			return "", ErrExpired
		}
		s.log.Debug("cache hit", "short_code", code)
		go s.incrementClicks(code)
		return sl.OriginalURL, nil
	}

	sl, err := s.repo.FindByShortCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("resolve shortlink: %w", err)
	}

	if isExpired(sl) {
		return "", ErrExpired
	}

	s.setCache(sl)
	go s.incrementClicks(code)

	return sl.OriginalURL, nil
}

func (s *shortlinkService) setCache(sl *repository.Shortlink) {
	cache.Set(s.cache, sl.ShortCode, sl)
	cache.Set(s.cache, urlCacheKey(sl.OriginalURL), sl)
}

func (s *shortlinkService) incrementClicks(code string) {
	if err := s.repo.IncrementClicks(context.Background(), code); err != nil {
		s.log.Error("increment clicks", "short_code", code, "error", err)
	}
}

func isExpired(sl *repository.Shortlink) bool {
	return sl.ExpiresAt != nil && time.Now().UTC().After(*sl.ExpiresAt)
}

func urlCacheKey(url string) string {
	return "url:" + url
}

func (s *shortlinkService) toResponse(sl *repository.Shortlink) *CreateResponse {
	return &CreateResponse{
		ID:          sl.ID,
		ShortCode:   sl.ShortCode,
		ShortURL:    s.baseURL + "/" + sl.ShortCode,
		OriginalURL: sl.OriginalURL,
		ExpiresAt:   sl.ExpiresAt,
		CreatedAt:   sl.CreatedAt,
	}
}

func generateID(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b)[:length], nil
}
