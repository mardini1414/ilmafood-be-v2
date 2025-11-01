package middleware

import (
	"ilmafood/internal/config"
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	User *dto.UserResponse `json:"user"`
	jwt.RegisteredClaims
}

func JWTAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.Error(pkg.NewHttpError(http.StatusUnauthorized, "Unauthorized", nil))
			ctx.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.Error(pkg.NewHttpError(http.StatusUnauthorized, "Unauthorized", nil))
			ctx.Abort()
			return
		}

		jwtClaims := CustomClaims{}

		token, err := jwt.ParseWithClaims(parts[1], &jwtClaims, func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.JwtSecret), nil
		})

		if err != nil || !token.Valid {
			ctx.Error(pkg.NewHttpError(http.StatusUnauthorized, "Unauthorized", err))
			ctx.Abort()
			return
		}

		if claims, ok := token.Claims.(*CustomClaims); ok {
			user := claims.User
			ctx.Set("user", user)
		} else {
			ctx.Error(pkg.NewHttpError(http.StatusUnauthorized, "Unauthorized", nil))
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
