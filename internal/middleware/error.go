package middleware

import (
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if httpError, ok := err.(*pkg.HttpError); ok {
				c.JSON(httpError.Code, pkg.APIResponse{
					Success: false,
					Message: httpError.Message,
					Errors:  httpError.Detail,
				})
				return
			}

			c.JSON(http.StatusInternalServerError, pkg.APIResponse{
				Success: false,
				Message: "Internal server error",
				Errors:  err.Error(),
			})
		}

	}
}
