package utils

import "github.com/gin-gonic/gin"

// RespondWithError sends a standard JSON error response
func RespondWithError(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{"error": message})
}

// RespondWithJSON sends a standard JSON success response
func RespondWithJSON(c *gin.Context, code int, payload interface{}) {
	c.JSON(code, payload)
}
