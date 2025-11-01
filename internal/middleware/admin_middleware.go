package middleware

import (
	"ilmafood/internal/constant"
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		user, _ := ctx.Get("user")

		if user == nil {
			ctx.Error(pkg.NewHttpError(http.StatusForbidden, "Forbidden", nil))
			ctx.Abort()
			return
		}

		role := user.(*dto.UserResponse).Role

		if role != constant.ROLE_ADMIN {
			ctx.Error(pkg.NewHttpError(http.StatusForbidden, "Forbidden", nil))
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
