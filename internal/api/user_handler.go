package api

import (
	"net/http"
	"time"

	"siuu-wallet/internal/storage"
	"siuu-wallet/pkg/models"

	"github.com/gin-gonic/gin"
)

func RegisterUser(c *gin.Context) {
	var newUser models.User

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid registration data"})
		return
	}

	newUser.CreatedAt = time.Now()
	newUser.IsLocked = false

	query := `INSERT INTO users (public_id, public_key, public_salt, auth_verifier, last_state_hash, last_sequence_id, support_hash, created_at, is_locked) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := storage.DB.Exec(query,
		newUser.PublicID,
		newUser.PublicKey,
		newUser.PublicSalt,
		newUser.AuthVerifier,
		newUser.LastStateHash,
		0,
		newUser.SupportHash,
		newUser.CreatedAt,
		newUser.IsLocked,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Siuuu! Registration successful", "id": newUser.PublicID})
}

func GetUserProfile(c *gin.Context) {
	id := c.Param("id")

	var user models.User

	query := `SELECT public_id, public_key, public_salt, created_at FROM users WHERE public_id = ?`

	err := storage.DB.QueryRow(query, id).Scan(
		&user.PublicID,
		&user.PublicKey,
		&user.PublicSalt,
		&user.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}
