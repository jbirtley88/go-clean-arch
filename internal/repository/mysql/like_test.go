package mysql_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	sqlmock "gopkg.in/DATA-DOG/go-sqlmock.v1"

	"github.com/bxcodec/go-clean-arch/domain"
	mysqlRepo "github.com/bxcodec/go-clean-arch/internal/repository/mysql"
)

func TestStoreLike(t *testing.T) {
	now := time.Now()
	like := &domain.Like{
		ArticleID: 1,
		CreatedAt: now,
	}

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	query := `INSERT INTO article_like SET article_id=\?, created_at=\?`
	prep := mock.ExpectPrepare(query)
	prep.ExpectExec().WithArgs(like.ArticleID, like.CreatedAt).WillReturnResult(sqlmock.NewResult(1, 1))

	a := mysqlRepo.NewLikeRepository(db)

	err = a.Store(context.TODO(), like)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), like.ID)
}
