package models

type UTXOCommitment struct {
	ID             string `json:"id"`
	CommitmentHash string `json:"commitment_hash"`
	EphemeralKey   string `json:"ephemeral_key"`
}

type Nullifier struct {
	Hash    string `json:"hash"`
	SpentAt int64  `json:"spent_at"`
}

type TransactionPayload struct {
	Proof          string   `json:"proof"`
	Nullifiers     []string `json:"nullifiers"`
	NewCommitments []string `json:"new_commitments"`
	Signature      string   `json:"signature"`
}
