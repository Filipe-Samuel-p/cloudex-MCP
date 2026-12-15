package user

import (
	"log"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepository *UserRepository
}

func (s UserService) CreateNewUser(dto UserCreate) (UserResponse, error) {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing the password: %v", err)
		return UserResponse{}, err
	}

	newUser := User{
		Name:     dto.Name,
		Email:    dto.Email,
		Password: string(hashPassword),
		Role:     ViewerRole,
	}

	createdUser, err := s.UserRepository.CreateNewUser(newUser)
	if err != nil {
		log.Printf("Error on create new user - service: %v", err)
		return UserResponse{}, err
	}

	userResponse := UserResponse{
		UserID: createdUser.UserID,
		Name:   createdUser.Name,
		Email:  createdUser.Email,
	}

	log.Println("User created successfully - service")

	return userResponse, nil
}
