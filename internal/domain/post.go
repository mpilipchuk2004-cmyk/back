package domain

import "time"

type Post struct {
	AuthorID  int       `json:"authorID"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
	Likes     []*Like   `json:"likes"`
}

func NewPost(authorID int, text string) (*Post, error) {
	if authorID == 0 {
		return nil, ErrPostAuthorIdEmpty
	}

	if text == "" {
		return nil, ErrPostTextEmpty
	}

	return &Post{
		AuthorID:  authorID,
		Text:      text,
		CreatedAt: time.Now(),
		Likes:     make([]*Like, 0),
	}, nil
}

func (p *Post) Like(like Like) error {
	for _, v := range p.Likes {
		if v != nil && v.PostID == like.PostID && v.AuthorID == like.AuthorID {
			return ErrLikeAlreadyExist
		}
	}

	p.Likes = append(p.Likes, &like)

	return nil
}
