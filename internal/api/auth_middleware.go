package api

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"net/http"

	"siuu-wallet/internal/storage"

	"github.com/gin-gonic/gin"
)

func RequireSignature() gin.HandlerFunc {
	return func(c *gin.Context) {
		signatureBase64 := c.GetHeader("X-Signature")
		publicID := c.GetHeader("X-Public-ID")

		if signatureBase64 == "" || publicID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing X-Signature or X-Public-ID headers"})
			c.Abort()
			return
		}

		signatureBytes, err := base64.StdEncoding.DecodeString(signatureBase64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature format"})
			c.Abort()
			return
		}

		var publicKeyBase64 string
		err = storage.DB.QueryRow("SELECT public_key FROM users WHERE public_id = ?", publicID).Scan(&publicKeyBase64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found or unauthorized"})
			c.Abort()
			return
		}

		publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKeyBase64)
		if err != nil || len(publicKeyBytes) != ed25519.PublicKeySize {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Corrupted public key in database"})
			c.Abort()
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read request content"})
			c.Abort()
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		if !ed25519.Verify(publicKeyBytes, bodyBytes, signatureBytes) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Cryptographic signature validation failed"})
			c.Abort()
			return
		}

		c.Next()
	}
}
