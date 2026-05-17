package postapi

import (
	"net/http"

	"app/internal/application/post"
	"app/internal/infrastructure/http/gin/errors"

	"github.com/gin-gonic/gin"
)

func (h *postHandler) CreatePost(ctx *gin.Context) {
	var req CreatePostRequest
	err := ctx.BindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.MustGet("userID").(uint)

	postService := getPostServiceFromContext(ctx)

	post, err := postService.Create(post.CreatePostCommand{
		URL:      req.URL,
		Content:  req.Content,
		AuthorID: userID,
	})
	if err != nil {
		errors.ErrorHandler(ctx, err)
		return
	}

	response := CreatePostResponse{
		ID:       post.ID,
		URL:      post.URL,
		Content:  post.Content,
		AuthorID: post.AuthorID,
	}

	ctx.JSON(http.StatusCreated, response)
}

type CreatePostRequest struct {
	URL     string `json:"url" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type CreatePostResponse struct {
	ID       uint   `json:"id"`
	URL      string `json:"url"`
	Content  string `json:"content"`
	AuthorID uint   `json:"author_id"`
}
