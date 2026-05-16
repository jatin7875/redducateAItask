package controllers

import (
	"net/http"

	"auth-system/database"
	"auth-system/models"
	"auth-system/utils"

	"github.com/gin-gonic/gin"
)

// GetProfile returns the profile of the currently logged-in user
func GetProfile(c *gin.Context) {
	// user_id is set in the context by the AuthMiddleware
	userID, exists := c.Get("user_id")
	if !exists {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "User not found")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{"user": user})
}

// GetUsers returns a list of all users. Accessible only by admin.
func GetUsers(c *gin.Context) {
	var users []models.User
	if err := database.DB.Find(&users).Error; err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{"users": users})
}
