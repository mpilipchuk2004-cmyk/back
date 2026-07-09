package domain

type CreatePostRequest struct {
	AuthorID int    `json:"author_id"`
	Text     string `json:"text"`
}

type CreateUserRequest struct {
	Username string `json:"user_name"`
	Fullname string `json:"full_name"`
}

type CreateLikeRequest struct {
	AuthorID int `json:"author_id"`
	PostID   int `json:"post_id"`
}
