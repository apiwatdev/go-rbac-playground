package rbac

import (
	"fmt"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/auth"
	"github.com/gin-gonic/gin"
)

func GetAccessClaims(c *gin.Context) (*auth.AccessClaims, bool) {
	v, exists := c.Get(auth.AccessClaimsKey)
	if !exists {
		return nil, false
	}

	claims, ok := v.(*auth.AccessClaims)
	if !ok {
		return nil, false
	}

	return claims, true
}

func MustGetAccessClaims(c *gin.Context) *auth.AccessClaims {
	claims, ok := GetAccessClaims(c)
	if !ok || claims == nil {
		panic(fmt.Sprintf("access claims not found in context, path=%s", c.FullPath()))
	}
	return claims
}
