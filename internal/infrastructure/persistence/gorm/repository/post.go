package repository

import (
	"errors"
	"time"

	"app/internal/domain/post"

	"gorm.io/gorm"
)

type GormPostRepository struct {
	*Repository[*post.Post]
}

func NewGormPostRepository(db *gorm.DB) *GormPostRepository {
	return &GormPostRepository{
		NewRepository[*post.Post](db),
	}
}

func (r *GormPostRepository) FindTodayPostByAuthorID(authorID uint) (*post.Post, error) {
	var p post.Post

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.Add(24 * time.Hour)

	err := r.db.
		Where("author_id = ? AND created_at >= ? AND created_at < ?", authorID, start, end).
		First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}
