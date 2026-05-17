package post

import (
	"app/internal/domain/post"
)

func (s *postService) Create(cmd CreatePostCommand) (*post.Post, error) {
	u, err := s.userReader.GetByID(cmd.AuthorID)
	if err != nil {
		return nil, err
	}

	if u == nil {
		return nil, post.ErrPostAuthorNotFound
	}

	todayPost, err := s.reader.GetTodayPost(cmd.AuthorID)
	if err != nil {
		return nil, err
	}

	if todayPost != nil {
		return nil, post.ErrAlreadyPostedToday
	}

	post, err := post.NewPost(cmd.URL, cmd.Content, cmd.AuthorID)
	if err != nil {
		return nil, err
	}

	err = s.repository.Create(post)
	if err != nil {
		return nil, err
	}

	return post, nil
}

type CreatePostCommand struct {
	URL      string
	Content  string
	AuthorID uint
}
