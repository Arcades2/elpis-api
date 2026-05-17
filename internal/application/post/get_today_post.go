package post

import "app/internal/domain/post"

func (r *postReaderService) GetTodayPost(authorID uint) (*post.Post, error) {
	p, err := r.PostRepository.FindTodayPostByAuthorID(authorID)
	if err != nil {
		return nil, post.ErrPostNotFound
	}

	return p, nil
}
