package domain

type User struct {
	Username string
	Fullname string
}

func NewUser(username string, fullname string) (*User, error) {

	if username == "" {
		return nil, ErrUsernameEmpty
	}

	if fullname == "" {
		return nil, ErrUserFullnameEmpty
	}

	return &User{
		Username: username,
		Fullname: fullname,
	}, nil
}
