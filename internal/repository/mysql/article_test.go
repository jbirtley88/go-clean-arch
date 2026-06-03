package mysql_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	sqlmock "gopkg.in/DATA-DOG/go-sqlmock.v1"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/bxcodec/go-clean-arch/internal/repository"
	articleMysqlRepo "github.com/bxcodec/go-clean-arch/internal/repository/mysql"
)

func TestFetchArticle(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	mockArticles := []domain.Article{
		{
			ID: 1, Title: "title 1", Content: "content 1",
			Author: domain.Author{ID: 1}, UpdatedAt: time.Now(), CreatedAt: time.Now(), LikeCount: 3,
		},
		{
			ID: 2, Title: "title 2", Content: "content 2",
			Author: domain.Author{ID: 1}, UpdatedAt: time.Now(), CreatedAt: time.Now(), LikeCount: 0,
		},
	}

	rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "updated_at", "created_at", "like_count"}).
		AddRow(mockArticles[0].ID, mockArticles[0].Title, mockArticles[0].Content,
			mockArticles[0].Author.ID, mockArticles[0].UpdatedAt, mockArticles[0].CreatedAt, mockArticles[0].LikeCount).
		AddRow(mockArticles[1].ID, mockArticles[1].Title, mockArticles[1].Content,
			mockArticles[1].Author.ID, mockArticles[1].UpdatedAt, mockArticles[1].CreatedAt, mockArticles[1].LikeCount)

	query := `SELECT\s+a\.id,\s+a\.title,\s+a\.content,\s+a\.author_id,\s+a\.updated_at,\s+a\.created_at,\s+\(SELECT COUNT\(\*\) FROM article_like al WHERE al\.article_id = a\.id\) AS like_count\s+FROM\s+article a\s+WHERE\s+a\.created_at > \?\s+ORDER BY a\.created_at\s+LIMIT \?`

	mock.ExpectQuery(query).WillReturnRows(rows)
	a := articleMysqlRepo.NewArticleRepository(db)
	cursor := repository.EncodeCursor(mockArticles[1].CreatedAt)
	num := int64(2)
	list, nextCursor, err := a.Fetch(context.TODO(), cursor, num)
	assert.NotEmpty(t, nextCursor)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
	assert.Equal(t, int64(3), list[0].LikeCount)
}

func TestGetArticleByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "updated_at", "created_at", "like_count"}).
		AddRow(1, "title 1", "Content 1", 1, time.Now(), time.Now(), 5)

	query := `SELECT a\.id,a\.title,a\.content, a\.author_id, a\.updated_at, a\.created_at, \(SELECT COUNT\(\*\) FROM article_like al WHERE al\.article_id = a\.id\) AS like_count FROM article a WHERE a\.id = \?`

	mock.ExpectQuery(query).WillReturnRows(rows)
	a := articleMysqlRepo.NewArticleRepository(db)

	anArticle, err := a.GetByID(context.TODO(), int64(1))
	assert.NoError(t, err)
	assert.NotNil(t, anArticle)
	assert.Equal(t, int64(5), anArticle.LikeCount)
}

func TestStoreArticle(t *testing.T) {
	now := time.Now()
	ar := &domain.Article{
		Title:     "Judul",
		Content:   "Content",
		CreatedAt: now,
		UpdatedAt: now,
		Author: domain.Author{
			ID:   1,
			Name: "Iman Tumorang",
		},
	}
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	query := "INSERT  article SET title=\\? , content=\\? , author_id=\\?, updated_at=\\? , created_at=\\?"
	prep := mock.ExpectPrepare(query)
	prep.ExpectExec().WithArgs(ar.Title, ar.Content, ar.Author.ID, ar.CreatedAt, ar.UpdatedAt).WillReturnResult(sqlmock.NewResult(12, 1))

	a := articleMysqlRepo.NewArticleRepository(db)

	err = a.Store(context.TODO(), ar)
	assert.NoError(t, err)
	assert.Equal(t, int64(12), ar.ID)
}

func TestGetArticleByTitle(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "updated_at", "created_at", "like_count"}).
		AddRow(1, "title 1", "Content 1", 1, time.Now(), time.Now(), 0)

	query := `SELECT a\.id,a\.title,a\.content, a\.author_id, a\.updated_at, a\.created_at, \(SELECT COUNT\(\*\) FROM article_like al WHERE al\.article_id = a\.id\) AS like_count FROM article a WHERE a\.title = \?`

	mock.ExpectQuery(query).WillReturnRows(rows)
	a := articleMysqlRepo.NewArticleRepository(db)

	anArticle, err := a.GetByTitle(context.TODO(), "title 1")
	assert.NoError(t, err)
	assert.NotNil(t, anArticle)
}

func TestDeleteArticle(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	query := "DELETE FROM article WHERE id = \\?"

	prep := mock.ExpectPrepare(query)
	prep.ExpectExec().WithArgs(12).WillReturnResult(sqlmock.NewResult(12, 1))

	a := articleMysqlRepo.NewArticleRepository(db)

	num := int64(12)
	err = a.Delete(context.TODO(), num)
	assert.NoError(t, err)
}

func TestUpdateArticle(t *testing.T) {
	now := time.Now()
	ar := &domain.Article{
		ID:        12,
		Title:     "Judul",
		Content:   "Content",
		CreatedAt: now,
		UpdatedAt: now,
		Author: domain.Author{
			ID:   1,
			Name: "Iman Tumorang",
		},
	}

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	query := "UPDATE article set title=\\?, content=\\?, author_id=\\?, updated_at=\\? WHERE ID = \\?"

	prep := mock.ExpectPrepare(query)
	prep.ExpectExec().WithArgs(ar.Title, ar.Content, ar.Author.ID, ar.UpdatedAt, ar.ID).WillReturnResult(sqlmock.NewResult(12, 1))

	a := articleMysqlRepo.NewArticleRepository(db)

	err = a.Update(context.TODO(), ar)
	assert.NoError(t, err)
}
