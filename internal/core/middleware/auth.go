package middleware

import (
	"net/http"
	"strings"

	"tenderin-api/internal/core/jwt"
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"

	"github.com/gin-gonic/gin"
)

const CtxUserKey = "auth_user"

func Auth(j *jwt.JWT, users ports.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "missing bearer token"})
			c.Abort()
			return
		}
		raw := strings.TrimPrefix(h, "Bearer ")
		claims, err := j.ParseAccess(raw)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid token"})
			c.Abort()
			return
		}
		u, err := users.FindByIDActive(claims.UserID)
		if err != nil || u == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "user not found or inactive"})
			c.Abort()
			return
		}
		c.Set(CtxUserKey, u)
		c.Next()
	}
}

func MustUser(c *gin.Context) *entities.User {
	v, ok := c.Get(CtxUserKey)
	if !ok {
		panic("auth user missing")
	}
	u, ok := v.(*entities.User)
	if !ok {
		panic("auth user invalid type")
	}
	return u
}

func Me() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := MustUser(c)
		response.OK(c, gin.H{
			"id":    u.ID,
			"name":  u.Name,
			"email": u.Email,
			"plan": gin.H{
				"code":                         u.Plan.Code,
				"name":                         u.Plan.Name,
				"max_lpse":                     u.Plan.MaxLPSE,
				"allow_filter_jenis_pengadaan": u.Plan.AllowFilterJenisPengadaan,
			},
		})
	}
}
