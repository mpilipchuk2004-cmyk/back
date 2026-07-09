package domain

type Like struct {
	PostID   int `json:"postID"`
	AuthorID int `json:"authorID"`
}

func NewLike(postID int, authorID int) (*Like, error) {

	if postID == 0 {
		return nil, ErrLikePostIdEmpty
	}

	if authorID == 0 {
		return nil, ErrLikeAuthorIdEmpty
	}

	return &Like{
		PostID:   postID,
		AuthorID: authorID,
	}, nil
}
