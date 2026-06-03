package domain

import "time"

type ArticleLike struct {
	ID        int64
	ArticleID int64
	CreatedAt time.Time
}
