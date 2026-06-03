package like

import (
	"context"
	"time"

	"github.com/bxcodec/go-clean-arch/domain"
)

// LikeRepository represents the like's repository contract
//
//go:generate mockery --name LikeRepository
type LikeRepository interface {
	Store(ctx context.Context, like *domain.ArticleLike) error
}

// ArticleRepository is the subset of article operations this service needs
//
//go:generate mockery --name ArticleRepository
type ArticleRepository interface {
	GetByID(ctx context.Context, id int64) (domain.Article, error)
}

type Service struct {
	likeRepo    LikeRepository
	articleRepo ArticleRepository
}

func NewService(likeRepo LikeRepository, articleRepo ArticleRepository) *Service {
	return &Service{likeRepo: likeRepo, articleRepo: articleRepo}
}

func (s *Service) LikeArticle(ctx context.Context, articleID int64) error {
	_, err := s.articleRepo.GetByID(ctx, articleID)
	if err != nil {
		return err
	}
	return s.likeRepo.Store(ctx, &domain.ArticleLike{
		ArticleID: articleID,
		CreatedAt: time.Now(),
	})
}
