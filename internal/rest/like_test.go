package rest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/bxcodec/go-clean-arch/internal/rest"
	"github.com/bxcodec/go-clean-arch/internal/rest/mocks"
)

func TestAddLike(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockSvc := new(mocks.LikeService)
		mockSvc.On("AddLike", mock.Anything, int64(1)).Return(nil)

		e := echo.New()
		req, err := http.NewRequestWithContext(context.TODO(), echo.POST, "/articles/1/like", strings.NewReader(""))
		assert.NoError(t, err)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/articles/:id/like")
		c.SetParamNames("id")
		c.SetParamValues("1")

		handler := rest.LikeHandler{Service: mockSvc}
		err = handler.AddLike(c)
		require.NoError(t, err)

		assert.Equal(t, http.StatusCreated, rec.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("invalid-id", func(t *testing.T) {
		mockSvc := new(mocks.LikeService)

		e := echo.New()
		req, err := http.NewRequestWithContext(context.TODO(), echo.POST, "/articles/abc/like", strings.NewReader(""))
		assert.NoError(t, err)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/articles/:id/like")
		c.SetParamNames("id")
		c.SetParamValues("abc")

		handler := rest.LikeHandler{Service: mockSvc}
		err = handler.AddLike(c)
		require.NoError(t, err)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("service-error", func(t *testing.T) {
		mockSvc := new(mocks.LikeService)
		mockSvc.On("AddLike", mock.Anything, int64(1)).Return(domain.ErrInternalServerError)

		e := echo.New()
		req, err := http.NewRequestWithContext(context.TODO(), echo.POST, "/articles/1/like", strings.NewReader(""))
		assert.NoError(t, err)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/articles/:id/like")
		c.SetParamNames("id")
		c.SetParamValues("1")

		handler := rest.LikeHandler{Service: mockSvc}
		err = handler.AddLike(c)
		require.NoError(t, err)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		mockSvc.AssertExpectations(t)
	})
}
