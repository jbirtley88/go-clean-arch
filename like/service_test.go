package like_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/bxcodec/go-clean-arch/like"
	"github.com/bxcodec/go-clean-arch/like/mocks"
)

func TestLikeArticle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockLikeRepo := new(mocks.LikeRepository)
		mockArticleRepo := new(mocks.ArticleRepository)

		mockArticle := domain.Article{ID: 1, Title: "Test Article"}
		mockArticleRepo.On("GetByID", mock.Anything, int64(1)).Return(mockArticle, nil).Once()
		mockLikeRepo.On("Store", mock.Anything, mock.AnythingOfType("*domain.ArticleLike")).Return(nil).Once()

		svc := like.NewService(mockLikeRepo, mockArticleRepo)
		err := svc.LikeArticle(context.TODO(), 1)

		assert.NoError(t, err)
		mockLikeRepo.AssertExpectations(t)
		mockArticleRepo.AssertExpectations(t)
	})

	t.Run("article-not-found", func(t *testing.T) {
		mockLikeRepo := new(mocks.LikeRepository)
		mockArticleRepo := new(mocks.ArticleRepository)

		mockArticleRepo.On("GetByID", mock.Anything, int64(99)).Return(domain.Article{}, domain.ErrNotFound).Once()

		svc := like.NewService(mockLikeRepo, mockArticleRepo)
		err := svc.LikeArticle(context.TODO(), 99)

		assert.ErrorIs(t, err, domain.ErrNotFound)
		mockLikeRepo.AssertNotCalled(t, "Store")
		mockArticleRepo.AssertExpectations(t)
	})

	t.Run("store-fails", func(t *testing.T) {
		mockLikeRepo := new(mocks.LikeRepository)
		mockArticleRepo := new(mocks.ArticleRepository)

		mockArticle := domain.Article{ID: 1, Title: "Test Article"}
		mockArticleRepo.On("GetByID", mock.Anything, int64(1)).Return(mockArticle, nil).Once()
		mockLikeRepo.On("Store", mock.Anything, mock.AnythingOfType("*domain.ArticleLike")).Return(domain.ErrInternalServerError).Once()

		svc := like.NewService(mockLikeRepo, mockArticleRepo)
		err := svc.LikeArticle(context.TODO(), 1)

		assert.ErrorIs(t, err, domain.ErrInternalServerError)
		mockLikeRepo.AssertExpectations(t)
		mockArticleRepo.AssertExpectations(t)
	})
}
