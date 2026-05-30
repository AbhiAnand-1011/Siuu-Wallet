package identity

import (
	"crypto/sha256"
	"fmt"
	"math/big"
)

func Generate16DigitID(hardwareID, salt string) string {
	h := sha256.New()
	h.Write([]byte(hardwareID + salt))
	hashBytes := h.Sum(nil)

	i := new(big.Int).SetBytes(hashBytes)

	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(16), nil)

	idBigInt := new(big.Int).Mod(i, limit)

	return fmt.Sprintf("%016d", idBigInt)
}
