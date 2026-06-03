package like

import (
	"context"
	"time"

	"github.com/bxcodec/go-clean-arch/domain"
)

// LikeRepository represent the like's repository contract
//
//go:generate mockery --name LikeRepository
type LikeRepository interface {
	Store(ctx context.Context, like *domain.Like) error
}

// Service is the like usecase service
type Service struct {
	likeRepo LikeRepository
}

// NewService creates a new like service object
func NewService(repo LikeRepository) *Service {
	return &Service{likeRepo: repo}
}

// AddLike records a new like for the given article
func (s *Service) AddLike(ctx context.Context, articleID int64) error {
	like := &domain.Like{
		ArticleID: articleID,
		CreatedAt: time.Now(),
	}
	return s.likeRepo.Store(ctx, like)
}
