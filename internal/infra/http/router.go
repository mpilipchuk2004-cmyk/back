package http

import "github.com/gin-gonic/gin"

func NewRouter(userService UserService, postService PostService) *gin.Engine {
	router := gin.Default()

	user := NewUserHandlers(userService)
	post := NewPostHandlers(postService)

	router.POST("/register", user.Create)
	router.GET("/users/:id", user.FindUser)
	router.GET("/users", user.ListUser)

	router.POST("/posts", post.Create)
	router.POST("/posts/like", post.Like)
	router.GET("/posts/:id", post.Find)
	router.GET("/posts", post.ListPost)

	return router
}
