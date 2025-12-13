package shortener

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/akshaym-5/go-url-shortener/pkg/logger"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	repo    *Repo
	baseURL string
	log     *logger.Logger
}

func NewService(repo *Repo, baseURL string, log *logger.Logger) *Service {
	return &Service{repo: repo, baseURL: strings.TrimRight(baseURL, "/"), log: log}
}

func (s *Service) generateID(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		s.log.Error().Err(err).Msg("failed to generate random bytes")
		return "", err
	}
	sid := base64.RawURLEncoding.EncodeToString(b)
	if len(sid) < n { // unlikely
		s.log.Error().Msg("generated ID is shorter than expected")
		return sid, nil
	}
	return sid[:n], nil
}

func (s *Service) Create(ctx context.Context, original, custom string) (string, error) {
	if original == "" {
		s.log.Error().Err(errors.New("Original url is required"))
		return "", errors.New("original url required")
	}

	shortID := custom
	if shortID == "" {
		id, err := s.generateID(6)
		if err != nil {
			return "", err
		}
		shortID = id
	}

	// conflict check
	existing, err := s.repo.Get(shortID)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to check for existing short ID")
		return "", err
	}
	if existing != "" {
		s.log.Error().Msgf("custom alias %s already in use", shortID)
		return "", errors.New("alias already in use")
	}

	if err := s.repo.Save(shortID, original); err != nil {
		s.log.Error().Err(err).Msg("failed to save short URL")
		return "", err
	}

	if err := s.repo.rdb.Set(ctx, "short:"+shortID, original, 0).Err(); err != nil {
		s.log.Error().Err(err).Msg("failed to set cache")
		return "", err
	}
	return s.baseURL + "/" + shortID, nil
}

func (s *Service) Resolve(ctx context.Context, shortID string) (string, error) {
	val, err := s.repo.rdb.Get(ctx, "short:"+shortID).Result()
	if err != nil && err != redis.Nil {
		s.log.Error().Err(err).Msg("failed to get from cache")
		return "", err
	}

	if val != "" {
		s.log.Info().Msgf("cache hit for short ID %s", shortID)
		return val, nil
	}

	orig, err := s.repo.Get(shortID)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to get original URL from repo")
		return "", err
	}
	if orig == "" {
		s.log.Error().Msgf("original URL not found for short ID %s", shortID)
		return "", nil
	}

	if err := s.repo.rdb.Set(ctx, "short:"+shortID, orig, 0).Err(); err != nil {
		s.log.Error().Err(err).Msg("failed to set cache")
		return "", err
	}
	return orig, nil
}

func (s *Service) Delete(ctx context.Context, shortID string) error {
	if err := s.repo.Delete(shortID); err != nil {
		s.log.Error().Err(err).Msg("failed to delete short URL from database")
	}

	if err := s.repo.rdb.Del(ctx, "short:"+shortID).Err(); err != nil {
		s.log.Error().Err(err).Msg("failed to delete short URL from cache")
		return err
	}
	return nil
}
