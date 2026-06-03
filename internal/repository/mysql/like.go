package mysql

import (
	"context"
	"database/sql"

	"github.com/sirupsen/logrus"

	"github.com/bxcodec/go-clean-arch/domain"
)

type LikeRepository struct {
	Conn *sql.DB
}

func NewLikeRepository(conn *sql.DB) *LikeRepository {
	return &LikeRepository{conn}
}

func (r *LikeRepository) Store(ctx context.Context, like *domain.ArticleLike) error {
	query := `INSERT INTO article_like (article_id, created_at) VALUES (?, ?)`
	stmt, err := r.Conn.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	res, err := stmt.ExecContext(ctx, like.ArticleID, like.CreatedAt)
	if err != nil {
		logrus.Error(err)
		return err
	}
	lastID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	like.ID = lastID
	return nil
}
