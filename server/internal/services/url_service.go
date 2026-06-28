package services

import (
	"errors"
	"math/rand"
	"url-shortner/internal/models"
	"url-shortner/internal/repositories"

	"gorm.io/gorm"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const shortLen = 7

const maxAttempts = 5

type URLService struct {
	repo *repositories.URLRepository
}

func NewURLService(repo *repositories.URLRepository) *URLService {
	return &URLService{repo: repo}
}

func (s *URLService) Shorten(original string) (*models.URL, error) {
	if original == "" {
		return nil, errors.New("original URL is required")
	}

	for range maxAttempts {
		url := &models.URL{Original: original, Short: randomString(shortLen)}

		err := s.repo.Create(url)
		if err == nil {
			return url, nil
		}
		if !errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, err
		}
	}

	return nil, errors.New("could not generate a unique short code, please retry")
}

func (s *URLService) Resolve(short string) (*models.URL, error) {
	url, err := s.repo.FindByShort(short)
	if err != nil {
		return nil, err
	}

	_ = s.repo.IncrementClicks(short)
	return url, nil
}

func (s *URLService) ListAll() ([]models.URL, error) {
	return s.repo.FindAll()
}

func (s *URLService) Delete(short string) error {
	return s.repo.Delete(short)
}

func randomString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
