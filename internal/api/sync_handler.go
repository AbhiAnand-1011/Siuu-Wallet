package api

import (
	"database/sql"
	"net/http"

	"siuu-wallet/internal/storage"

	"github.com/gin-gonic/gin"
)

type SyncRequest struct {
	PublicID      string `json:"public_id" binding:"required"`
	NewStateHash  string `json:"new_state_hash" binding:"required"`
	NewSequenceID int    `json:"new_sequence_id" binding:"required"`
}

func SyncUserState(c *gin.Context) {
	var req SyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sync data"})
		return
	}

	var currentSequence int
	query := `SELECT last_sequence_id FROM users WHERE public_id = ?`

	err := storage.DB.QueryRow(query, req.PublicID).Scan(&currentSequence)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	if req.NewSequenceID != currentSequence+1 {
		c.JSON(http.StatusConflict, gin.H{
			"error":             "Sequence ID mismatch. Sync rejected to prevent replay attacks.",
			"expected_sequence": currentSequence + 1,
		})
		return
	}

	updateQuery := `UPDATE users SET last_state_hash = ?, last_sequence_id = ? WHERE public_id = ?`
	_, err = storage.DB.Exec(updateQuery, req.NewStateHash, req.NewSequenceID, req.PublicID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update state"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "State synced successfully",
		"current_sequence": req.NewSequenceID,
	})
}
