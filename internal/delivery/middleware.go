package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Handler) UserIdentity(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "auth header is not empty"})
		return
	}

	headerPart := strings.Split(header, " ")
	if len(headerPart) != 2 || headerPart[0] != "Bearer" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid type of auth"})
		return
	}

	userId, err := h.service.Login.ParseToken(headerPart[1])
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.Set("UserId", userId)
	c.Next()
}
