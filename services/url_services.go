package services

import (
	"errors"
	"net/url"
	"time"

	"url-shortner/models"
	"url-shortner/repositories"
	"url-shortner/utils"
)

type URLService struct {
	Repo *repositories.URLRepository
}

func NewURLService(
	repo *repositories.URLRepository,
) *URLService {

	return &URLService{
		Repo: repo,
	}
}

func (s *URLService) CreateShortURL(
	original string,
) (string, error) {

	_, err := url.ParseRequestURI(original)

	if err != nil {
		return "", errors.New("invalid url")
	}

	code := utils.GenerateShortCode(6)

	newURL := models.URL{
		OriginalURL: original,
		ShortCode:   code,
		Clicks:      0,
		CreatedAt:   time.Now(),
	}

	err = s.Repo.Create(newURL)

	if err != nil {
		return "", err
	}

	return code, nil
}

func (s *URLService) GetOriginalURL(
	code string,
) (string, error) {

	urlData, err := s.Repo.FindByCode(code)

	if err != nil {
		return "", err
	}

	return urlData.OriginalURL, nil
}

func (s *URLService) GetRecentURLs() ([]models.URL, error) {

	return s.Repo.GetRecent()
}

func (s *URLService) IncrementClicks(
	code string,
) error {

	return s.Repo.IncrementClicks(code)
}
