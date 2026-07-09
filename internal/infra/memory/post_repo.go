package memory

import (
	"practice/internal/domain"
	"sync"
)

type PostRespo struct {
	mtx    sync.RWMutex
	posts  map[int]*domain.Post
	nextID int
}

func NewPostRepo() *PostRespo {
	return &PostRespo{
		posts:  make(map[int]*domain.Post),
		nextID: 1,
	}
}

func (p *PostRespo) CreatePost(post domain.Post) (*domain.Post, error) {
	p.mtx.Lock()
	defer p.mtx.Unlock()

	p.posts[p.nextID] = &post
	p.nextID++

	return &post, nil
}

func (p *PostRespo) FindById(id int) (*domain.Post, error) {
	p.mtx.RLock()
	defer p.mtx.RUnlock()

	post, ok := p.posts[id]
	if !ok {
		return nil, domain.ErrPostNotFound
	}

	return post, nil
}

func (p *PostRespo) List() map[int]*domain.Post {
	p.mtx.RLock()
	defer p.mtx.RUnlock()

	tmp := make(map[int]*domain.Post, len(p.posts))

	for k, v := range p.posts {
		tmp[k] = v
	}

	return tmp
}
