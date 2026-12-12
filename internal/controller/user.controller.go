package controller

import (
	"net/http"

	"github.com/baophung020394/go/internal/service"
	"github.com/baophung020394/go/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

func (uc *UserController) GetUserByID(c *gin.Context) {

	c.JSON(http.StatusOK, response.ResponseData{
		Code:    1,
		Message: "success",
		Data:    []string{"baophong", "bedoanchimbu", "behuyloliquyenru"},
	})
}

// "message": uc.userService.GetInfoUser(),
// 		"users":   []string{"baophong", "bedoanchimbu", "behuyloliquyenru"},

func (uc *UserController) GetListUsers(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"users": []string{"baophong", "bedoanchimbu", "behuyloliquyenru"},
	})
}
