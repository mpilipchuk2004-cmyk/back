package service

import "practice/internal/domain"

type PostRepo interface {
	CreatePost(post domain.Post) (*domain.Post, error)
	FindById(id int) (*domain.Post, error)
	List() map[int]*domain.Post
}

type PostService struct {
	userRepo UserRepo
	postRepo PostRepo
}

func NewPostService(userRepo UserRepo, postRepo PostRepo) *PostService {
	return &PostService{
		userRepo: userRepo,
		postRepo: postRepo,
	}
}

func (p *PostService) Create(authorID int, text string) (*domain.Post, error) {

	if _, err := p.userRepo.FindById(authorID); err != nil {
		return &domain.Post{}, err
	}

	post, err := domain.NewPost(authorID, text)
	if err != nil {
		return nil, err
	}

	return p.postRepo.CreatePost(*post)
}

func (p *PostService) FindPost(id int) (*domain.Post, error) {
	return p.postRepo.FindById(id)
}

func (p *PostService) ListPost() map[int]*domain.Post {
	return p.postRepo.List()
}

func (p *PostService) Like(authorID int, postID int) error {
	post, err := p.postRepo.FindById(postID)
	if err != nil {
		return err
	}

	like, err := domain.NewLike(postID, authorID)
	if err != nil {
		return err
	}

	return post.Like(*like)
}
