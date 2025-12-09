package models

import (
	"errors"
	"regexp"
)

type User struct {
	BaseModel
	Name  string
	Email string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func (u *User) Validate() error {
	if u.Name == "" {
		return errors.New("user name cannot be empty")
	}
	
	if len(u.Name) < 2 {
		return errors.New("user name must be at least 2 characters")
	}
	
	if u.Email == "" {
		return errors.New("user email cannot be empty")
	}
	
	if !emailRegex.MatchString(u.Email) {
		return errors.New("invalid email format")
	}
	
	return nil
}