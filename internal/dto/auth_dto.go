package dto

import (
	"strings"

	"library-api/internal/model"
)

type RegisterRequest struct {
	Name     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"kata_sandi"`
}

func (r *RegisterRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(strings.ToLower(r.Email))

	if len(r.Name) < 2 {
		errs["nama"] = "nama must be at least 2 characters"
	}
	if !strings.Contains(r.Email, "@") || !strings.Contains(r.Email, ".") {
		errs["email"] = "valid email is required"
	}
	if len(r.Password) < 6 {
		errs["kata_sandi"] = "kata_sandi must be at least 6 characters"
	}

	return errs
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"kata_sandi"`
}

func (r *LoginRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Email = strings.TrimSpace(strings.ToLower(r.Email))

	if r.Email == "" {
		errs["email"] = "email is required"
	}
	if r.Password == "" {
		errs["kata_sandi"] = "kata_sandi is required"
	}

	return errs
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  *model.User `json:"pengguna"`
}
