package main

import (
	"log"
	"practice/internal/infra/http"
	"practice/internal/infra/memory"
	"practice/internal/service"
)

func main() {

	userRepo := memory.NewUserRepo()
	postRepo := memory.NewPostRepo()

	userService := service.NewUserService(userRepo)
	postService := service.NewPostService(userRepo, postRepo)

	router := http.NewRouter(userService, postService)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}

}
