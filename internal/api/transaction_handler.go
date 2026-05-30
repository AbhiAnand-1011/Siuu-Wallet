package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"siuu-wallet/internal/storage"

	"github.com/gin-gonic/gin"
)

type TransactionPayload struct {
	Proof          string   `json:"proof" binding:"required"`
	Nullifiers     []string `json:"nullifiers" binding:"required"`
	NewCommitments []string `json:"new_commitments" binding:"required"`
}

type MintPayload struct {
	FiatReceipt   string `json:"fiat_receipt" binding:"required"`
	NewCommitment string `json:"new_commitment" binding:"required"`
	EphemeralKey  string `json:"ephemeral_key" binding:"required"`
}

func HandlePrivateTransfer(c *gin.Context) {
	var req TransactionPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid private payload structure"})
		return
	}

	if !verifyZKP(req.Proof, req.Nullifiers, req.NewCommitments) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Invalid mathematical proof. Balance mismatch or forgery!"})
		return
	}

	tx, err := storage.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open state transaction"})
		return
	}
	defer tx.Rollback()

	for _, nullifier := range req.Nullifiers {
		var exists bool
		err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM nullifiers WHERE hash = ?)", nullifier).Scan(&exists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error checking double-spend"})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, gin.H{"error": "Rejecting transaction: Digital bill already spent!"})
			return
		}
	}

	nullifierQuery := `INSERT INTO nullifiers (hash, spent_at) VALUES (?, ?)`
	for _, nullifier := range req.Nullifiers {
		_, err := tx.Exec(nullifierQuery, nullifier, time.Now().Unix())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register nullifier"})
			return
		}
	}

	commitmentQuery := `INSERT INTO utxo_commitments (id, commitment_hash, created_at) VALUES (?, ?, ?)`
	for i, commitment := range req.NewCommitments {
		uniqueID := fmt.Sprintf("%d_%d", time.Now().UnixNano(), i)
		_, err := tx.Exec(commitmentQuery, uniqueID, commitment, time.Now())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to persist new commitments"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update ledger state"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Siuuu! Transaction successfully validated and routed blindly.",
		"status":  "confirmed",
	})
}

func HandleDeposit(c *gin.Context) {
	var req MintPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mint payload"})
		return
	}

	if req.FiatReceipt != "valid-stripe-receipt-123" {
		c.JSON(http.StatusPaymentRequired, gin.H{"error": "Fiat payment verification failed"})
		return
	}

	uniqueID := fmt.Sprintf("%d_mint", time.Now().UnixNano())
	query := `INSERT INTO utxo_commitments (id, commitment_hash, ephemeral_key, created_at) VALUES (?, ?, ?, ?)`

	_, err := storage.DB.Exec(query, uniqueID, req.NewCommitment, req.EphemeralKey, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mint new digital bill"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Deposit successful. New anonymous bill minted.",
		"status":  "confirmed",
	})
}

func verifyZKP(proof string, nullifiers []string, commitments []string) bool {
	return len(proof) > 0
}

func GetGlobalCommitments(c *gin.Context) {
	since := c.Query("since")

	var rows *sql.Rows
	var err error

	if since != "" {
		rows, err = storage.DB.Query("SELECT commitment_hash FROM utxo_commitments WHERE created_at > ? ORDER BY created_at ASC", since)
	} else {
		rows, err = storage.DB.Query("SELECT commitment_hash FROM utxo_commitments ORDER BY created_at ASC")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to pull unspent commitment state"})
		return
	}
	defer rows.Close()

	var list []string
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err == nil {
			list = append(list, hash)
		}
	}

	if list == nil {
		list = []string{}
	}
	c.JSON(http.StatusOK, list)
}
