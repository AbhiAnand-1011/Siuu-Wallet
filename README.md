# Wallet Backend: Zero-Knowledge Privacy Engine

## Overview
The Siuu Wallet Backend is a Web3-native cryptographic vault and privacy engine built in Go. Instead of utilizing traditional Web2 account balances, this system implements a strict UTXO (Unspent Transaction Output) model combined with Ed25519 cryptographic signatures. 

The server operates as a "blind mailman" - it verifies the mathematics and ownership of digital assets without ever knowing the real-world identity of the user or the exact amounts being transferred.

## Core Features
* **Zero-Knowledge Architecture:** Designed to verify mathematical proofs of transaction validity without exposing underlying transaction values.
* **Ed25519 Cryptographic Bouncer:** A custom middleware that verifies digital signatures against the raw JSON request body, preventing man-in-the-middle attacks and payload tampering.
* **Atomic Double-Spend Traps:** Leverages strict SQLite database transactions to guarantee that digital bills (Nullifiers) cannot be spent twice under any race condition.
* **Deterministic Anonymous Onboarding:** Generates 16-digit unique identifiers derived from hashed hardware IDs and salts, completely stripping away Personally Identifiable Information (PII).
* **Sliding Window Rate Limiter:** Protects the mathematically heavy ZKP verification engine from Denial of Service (DoS) attacks.

## Tech Stack
* **Language:** Go (Golang)
* **Database:** SQLite (Serverless, via modernc driver)
* **Router:** Gin HTTP Framework
* **Cryptography:** `crypto/ed25519`, `crypto/sha256`
* **Infrastructure:** Docker, Kubernetes ready

## Repository Structure
```text
.
├── cmd/
│   └── relay/
│       └── main.go                 # Application entry point and router setup
├── internal/
│   ├── api/
│   │   ├── auth_middleware.go      # Ed25519 signature verification
│   │   ├── rate_limiter.go         # Sliding window DoS protection
│   │   ├── sync_handler.go         # State synchronization with replay-attack protection
│   │   ├── transaction_handler.go  # UTXO ledger logic and atomic transfers
│   │   └── user_handler.go         # Anonymous onboarding
│   ├── identity/
│   │   └── generator.go            # Deterministic ID generation
│   └── storage/
│       └── database.go             # SQLite table initialization
├── k8s/
│   ├── deployment.yaml
│   └── service.yaml
├── pkg/
│   └── models/
│       ├── user.go                 # Cryptographic user models
│       └── wallet.go               # UTXO and Payload schemas
├── Dockerfile                      # Multi-stage Alpine Linux build
├── go.mod
└── go.sum
```

## API Reference

### Public Routes
* `POST /register` - Register a new cryptographic identity (Public ID and Ed25519 Public Key).
* `GET /profile/:id` - Fetch public cryptographic details for a specific user.
* `GET /commitments?since={timestamp}` - Pull newly minted UTXO commitments for client-side syncing and stealth address scanning.

### Secure Routes (Requires `X-Public-ID` and `X-Signature` Headers)
* `POST /transfer` - Submit a Zero-Knowledge payload (Proof, Nullifiers, New Commitments) to blindly route funds.
* `POST /deposit` - Fiat on-ramp verification to mint initial cryptographic bills.
* `POST /sync` - Backup an encrypted local wallet state to the server (protected against sequence replay attacks).

## Security Mechanisms Highlight
1. **The Request Body Trap:** The authentication middleware reads the raw `io.Reader` byte stream of the request body to verify the Ed25519 signature, ensuring that even a single altered character in the JSON payload invalidates the request.
2. **Atomic Reads/Writes:** During a `/transfer`, the check for previously spent bills (Nullifiers) and the insertion of new bills (Commitments) occur within a single database transaction block. If any step fails, the entire state rolls back.
3. **Sequence IDs:** The `/sync` endpoint enforces strict sequential numbering (`currentSequence + 1`), making it mathematically impossible for an attacker to force a user's wallet to sync to a compromised, older state hash.

## Setup and Installation

### Running Locally (Docker)
The application is containerized using a multi-stage Docker build for minimal footprint.

1. Build the image:
```bash
docker build -t siuu-wallet-backend .
```
2. Run the container:
```bash
docker run -p 8080:8080 siuu-wallet-backend
```

### Running Locally (Go Binary)
1. Ensure Go 1.20+ is installed.
2. Install dependencies:
```bash
go mod tidy
```
3. Build and run:
```bash
go run cmd/relay/main.go
```
The server will initialize `siuu.db` in the root directory and listen on port `8080`.
