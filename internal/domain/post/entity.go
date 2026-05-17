package post

import (
	"regexp"

	"app/internal/domain/common"
	"app/internal/domain/errors"
	"app/internal/domain/user"
)

type Post struct {
	ID       uint   `json:"id" gorm:"primaryKey,autoIncrement"`
	URL      string `json:"url" gorm:"type:text;not null"`
	Content  string `json:"content" gorm:"type:text;not null"`
	AuthorID uint
	Author   user.User `gorm:"foreignKey:AuthorID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	common.TimestampTracking
}

func NewPost(url, content string, authorID uint) (*Post, error) {
	post := &Post{
		URL:      url,
		Content:  content,
		AuthorID: authorID,
	}
	error := post.Validate()

	return post, error
}

func (e *Post) Validate() error {
	var errs []*errors.DomainError

	if e.URL == "" {
		errs = append(errs, ErrPostInvalidURL)
	} else {
		ok := regexp.MustCompile(
			`^(https?://)?(www\.)?(youtube\.com/watch\?v=[A-Za-z0-9_-]+|youtu\.be/[A-Za-z0-9_-]+|soundcloud\.com/[A-Za-z0-9_-]+/[A-Za-z0-9_-]+)(\?.*)?$`,
		).MatchString(e.URL)

		if !ok {
			errs = append(errs, ErrPostInvalidURL)
		}
	}

	if e.Content == "" {
		errs = append(errs, ErrPostInvalidContent)
	}

	if e.AuthorID == 0 {
		errs = append(errs, ErrPostInvalidAuthorID)
	}

	if len(errs) > 0 {
		return &errors.ValidationError{
			Errors: errs,
		}
	}

	return nil
}
