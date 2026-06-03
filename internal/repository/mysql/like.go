package mysql

import (
	"context"
	"database/sql"

	"github.com/bxcodec/go-clean-arch/domain"
)

// LikeRepository implements the like.LikeRepository interface
type LikeRepository struct {
	Conn *sql.DB
}

// NewLikeRepository creates an object that represents the like.LikeRepository interface
func NewLikeRepository(conn *sql.DB) *LikeRepository {
	return &LikeRepository{conn}
}

// Store inserts a new like record into the article_like table
func (m *LikeRepository) Store(ctx context.Context, like *domain.Like) error {
	query := `INSERT INTO article_like SET article_id=?, created_at=?`
	stmt, err := m.Conn.PrepareContext(ctx, query)
	if err != nil {
		return err
	}

	res, err := stmt.ExecContext(ctx, like.ArticleID, like.CreatedAt)
	if err != nil {
		return err
	}
	lastID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	like.ID = lastID
	return nil
}
