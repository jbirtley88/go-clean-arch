package mysql_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	sqlmock "gopkg.in/DATA-DOG/go-sqlmock.v1"

	"github.com/bxcodec/go-clean-arch/domain"
	likeMysqlRepo "github.com/bxcodec/go-clean-arch/internal/repository/mysql"
)

func TestStoreLike(t *testing.T) {
	now := time.Now()
	al := &domain.ArticleLike{
		ArticleID: 1,
		CreatedAt: now,
	}

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	query := "INSERT INTO article_like \\(article_id, created_at\\) VALUES \\(\\?, \\?\\)"
	prep := mock.ExpectPrepare(query)
	prep.ExpectExec().WithArgs(al.ArticleID, al.CreatedAt).WillReturnResult(sqlmock.NewResult(1, 1))

	r := likeMysqlRepo.NewLikeRepository(db)
	err = r.Store(context.TODO(), al)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), al.ID)
}
