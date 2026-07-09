package domain

import "errors"

var (
	ErrUserFullnameEmpty  = errors.New("Fullname canno't be empty")
	ErrUsernameEmpty      = errors.New("Username canno't be empty")
	ErrUserIsAlreadyExist = errors.New("User is already exist")
	ErrUserNotFound       = errors.New("User not found")
)

var (
	ErrLikeAuthorIdEmpty = errors.New("Author id canno't be empty")
	ErrLikePostIdEmpty   = errors.New("Post id canno't be empty")
	ErrLikeAlreadyExist  = errors.New("Like is already exist")
)

var (
	ErrPostAuthorIdEmpty = errors.New("Author id canno't be empty")
	ErrPostTextEmpty     = errors.New("Text canno't be empty")
	ErrPostNotFound      = errors.New("Post not found")
)
