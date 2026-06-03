package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/bxcodec/go-clean-arch/domain"
)

// LikeService represents the like usecase
//
//go:generate mockery --name LikeService
type LikeService interface {
	LikeArticle(ctx context.Context, articleID int64) error
}

// LikeHandler handles like HTTP requests
type LikeHandler struct {
	Service LikeService
}

// NewLikeHandler registers the like endpoint on the router
func NewLikeHandler(e *echo.Echo, svc LikeService) {
	handler := &LikeHandler{Service: svc}
	e.POST("/articles/:id/like", handler.LikeArticle)
}

// LikeArticle handles POST /articles/:id/like
func (h *LikeHandler) LikeArticle(c echo.Context) error {
	idP, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ResponseError{Message: domain.ErrBadParamInput.Error()})
	}

	ctx := c.Request().Context()
	err = h.Service.LikeArticle(ctx, int64(idP))
	if err != nil {
		return c.JSON(getStatusCode(err), ResponseError{Message: err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}
