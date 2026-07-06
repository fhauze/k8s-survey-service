package domain
import "context"

type User struct {
	ID           int
	Name         string
	Email        string
	PasswordHash string
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetById(ctx context.Context, id int) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)

	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int) error
}

type UserUsecase interface {
	Create(ctx context.Context, name string, email string, password_hash string) (*User, error)
	Login(ctx context.Context, email string, password string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
    GetUserById(ctx context.Context, id int) (*User, error)
	UpdateUser(ctx context.Context, id int, name string, email string) (*User, error)
	DeleteUser(ctx context.Context, id int) error
}