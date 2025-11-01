package auth

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *service) Login(req dto.LoginRequest) (string, dto.UserResponse, error) {
	user, err := s.repo.GetByEmail(req.Email)

	if err != nil {
		return "", dto.UserResponse{}, pkg.NewHttpError(http.StatusUnauthorized, "email or password is wrong", nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", dto.UserResponse{}, pkg.NewHttpError(http.StatusUnauthorized, "email or password is wrong", nil)
	}

	userClaims := dto.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.RoleID,
	}

	key := s.cfg.JwtSecret
	exp := time.Now().Add(time.Hour * 24).Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": userClaims.ID, "user": userClaims, "exp": exp})
	jwt, _ := token.SignedString([]byte(key))

	return jwt, userClaims, nil

}
