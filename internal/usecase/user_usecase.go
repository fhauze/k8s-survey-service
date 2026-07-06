package usecase

import (
	"context"
	"errors"
	"api-survey/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	UserRepositories domain.UserRepository
}

func NewUserUsecase(userRepo domain.UserRepository) domain.UserUsecase{
	return &userUseCase{
		UserRepositories: userRepo,
	}
}

func (uuc *userUseCase) Create(ctx context.Context,  name string, email string, password_hash string) (*domain.User, error) {
	user := &domain.User{
		Name:     name,
		Email:    email,
		PasswordHash: password_hash,
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return nil, err//errors.New("failed to hash password")
	}
	user.PasswordHash = string(hash)
	
	err = uuc.UserRepositories.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (uuc *userUseCase) Login(
	ctx context.Context,
	email string,
	password string,
) (*domain.User, error) {

	user, err := uuc.UserRepositories.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("email tidak ditemukan")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return nil, errors.New("password salah")
	}

	return user, nil
}

func (uuc *userUseCase) GetUserById(ctx context.Context, id int) (*domain.User, error) {
	user, err := uuc.UserRepositories.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user tidak ditemukan")
	}

	return user, nil
}

func (uuc *userUseCase) UpdateUser(
	ctx context.Context,
	id int,
	name string,
	email string,
) (*domain.User, error) {

	user, err := uuc.UserRepositories.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Name = name
	user.Email = email

	err = uuc.UserRepositories.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
func (uuc *userUseCase) DeleteUser(ctx context.Context, id int) error {
	err := uuc.UserRepositories.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (uuc *userUseCase) GetAll(ctx context.Context) ([]*domain.User, error){
	return uuc.UserRepositories.GetAll(ctx)
}