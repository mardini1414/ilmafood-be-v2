package auth

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *handler) Login(ctx *gin.Context) {
	req := dto.LoginRequest{}
	err := ctx.ShouldBind(&req)

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid request body", err))
		return
	}

	jwt, user, err := h.service.Login(req)

	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusCreated, pkg.APIResponse{
		Success: true,
		Message: "Login success",
		Data:    gin.H{"access_token": jwt, "user": user},
	})
}
