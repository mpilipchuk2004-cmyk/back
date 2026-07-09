package http

import (
	"net/http"
	"practice/internal/domain"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserService interface {
	Register(username string, fullname string) (*domain.User, error)
	FindUser(id int) (*domain.User, error)
	ListUser() map[int]*domain.User
}

type UserHandlers struct {
	userService UserService
}

func NewUserHandlers(service UserService) *UserHandlers {
	return &UserHandlers{
		userService: service,
	}
}

func (u *UserHandlers) Create(c *gin.Context) {
	var req domain.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	user, err := u.userService.Register(req.Username, req.Fullname)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (u *UserHandlers) FindUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	user, err := u.userService.FindUser(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, user)
}

func (u *UserHandlers) ListUser(c *gin.Context) {
	list := u.userService.ListUser()

	c.JSON(http.StatusOK, list)
}
