package http

import (
	"net/http"
	"practice/internal/domain"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostService interface {
	Create(authorID int, text string) (*domain.Post, error)
	FindPost(id int) (*domain.Post, error)
	ListPost() map[int]*domain.Post
	Like(authorID int, postID int) error
}

type PostHandlers struct {
	postService PostService
}

func NewPostHandlers(postService PostService) *PostHandlers {
	return &PostHandlers{
		postService: postService,
	}
}

func (p *PostHandlers) Create(c *gin.Context) {
	var req domain.CreatePostRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	post, err := p.postService.Create(req.AuthorID, req.Text)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, post)
}

func (p *PostHandlers) Find(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	post, err := p.postService.FindPost(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, post)
}

func (p *PostHandlers) ListPost(c *gin.Context) {
	list := p.postService.ListPost()

	c.JSON(http.StatusOK, list)
}

func (p *PostHandlers) Like(c *gin.Context) {
	var req domain.CreateLikeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	if err := p.postService.Like(req.AuthorID, req.PostID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Status(http.StatusOK)
}
