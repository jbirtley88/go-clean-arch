package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/bxcodec/go-clean-arch/domain"
)

// LikeService represent the like's usecases
//
//go:generate mockery --name LikeService
type LikeService interface {
	AddLike(ctx context.Context, articleID int64) error
}

// LikeHandler represent the httphandler for like
type LikeHandler struct {
	Service LikeService
}

// NewLikeHandler will initialize the like endpoint
func NewLikeHandler(e *echo.Echo, svc LikeService) {
	handler := &LikeHandler{Service: svc}
	e.POST("/articles/:id/like", handler.AddLike)
}

// AddLike handles POST /articles/:id/like
func (l *LikeHandler) AddLike(c echo.Context) error {
	idP, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, ResponseError{Message: domain.ErrNotFound.Error()})
	}

	id := int64(idP)
	ctx := c.Request().Context()

	err = l.Service.AddLike(ctx, id)
	if err != nil {
		return c.JSON(getStatusCode(err), ResponseError{Message: err.Error()})
	}

	return c.NoContent(http.StatusCreated)
}
