package response

import (
	"net/http"

	"tenderin-api/internal/core/errors"

	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, data)
}

func Fail(c *gin.Context, err error) {
	if ae, ok := err.(errors.AppError); ok {
		c.JSON(ae.Code, gin.H{"message": ae.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"message": "internal error"})
}
