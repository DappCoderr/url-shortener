package service

import (
    "context"

    "github.com/DappCoderr/url-shortener/internal/repository"
)

type URLService struct {
    repo *repository.URLRepository
}

func NewURLService(repo *repository.URLRepository) *URLService {
    return &URLService{repo: repo}
}

// CreateShortURL creates the DB row, encodes the returned id to base62,
// updates the row with the short code, and returns the short code.
func (s *URLService) CreateShortURL(ctx context.Context, originalURL string) (string, error) {
    id, err := s.repo.Create(ctx, originalURL)
    if err != nil {
        return "", err
    }

    short := EncodeBase62(id)

    if err := s.repo.UpdateShortCode(ctx, id, short); err != nil {
        return "", err
    }

    return short, nil
}
