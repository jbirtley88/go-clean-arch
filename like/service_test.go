package like_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bxcodec/go-clean-arch/like"
	"github.com/bxcodec/go-clean-arch/like/mocks"
)

func TestAddLike(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockRepo := new(mocks.LikeRepository)
		mockRepo.On("Store", mock.Anything, mock.AnythingOfType("*domain.Like")).Return(nil)

		svc := like.NewService(mockRepo)
		err := svc.AddLike(context.TODO(), int64(1))

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("repository-error", func(t *testing.T) {
		mockRepo := new(mocks.LikeRepository)
		mockRepo.On("Store", mock.Anything, mock.AnythingOfType("*domain.Like")).Return(errors.New("unexpected error"))

		svc := like.NewService(mockRepo)
		err := svc.AddLike(context.TODO(), int64(1))

		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}
