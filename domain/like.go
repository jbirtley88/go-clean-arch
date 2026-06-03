package domain

import "time"

// Like represents a like on an article
type Like struct {
	ID        int64     `json:"id"`
	ArticleID int64     `json:"article_id"`
	CreatedAt time.Time `json:"created_at"`
}
