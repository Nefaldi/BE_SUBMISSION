package dto

import (
	"strings"

	"library-api/internal/model"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *RegisterRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(strings.ToLower(r.Email))

	if len(r.Name) < 2 {
		errs["name"] = "name must be at least 2 characters"
	}
	if !strings.Contains(r.Email, "@") || !strings.Contains(r.Email, ".") {
		errs["email"] = "valid email is required"
	}
	if len(r.Password) < 6 {
		errs["password"] = "password must be at least 6 characters"
	}

	return errs
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *LoginRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Email = strings.TrimSpace(strings.ToLower(r.Email))

	if r.Email == "" {
		errs["email"] = "email is required"
	}
	if r.Password == "" {
		errs["password"] = "password is required"
	}

	return errs
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  *model.User `json:"user"`
}
