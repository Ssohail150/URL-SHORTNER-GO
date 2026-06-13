package services

import (
	"time"

	"url-shortner/models"
	"url-shortner/repositories"
)

type ClickService struct {
	Repo *repositories.ClickRepository
}

func NewClickService(
	repo *repositories.ClickRepository,
) *ClickService {

	return &ClickService{
		Repo: repo,
	}
}

func (s *ClickService) TrackClick(
	code string,
	ip string,
	userAgent string,
) error {

	click := models.Click{
		ShortCode: code,
		IPAddress: ip,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}

	return s.Repo.Create(click)
}
