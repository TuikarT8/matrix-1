package store

import (
	"acoprof/types"
	"os"
)

type CredentialsStore interface {
	SaveCredentials(creds *types.Credentials) error
	GetCredentialsByUsernameAndPassword(username string, password string) (*types.Credentials, error)
}

func NewCredentialsStore() CredentialsStore {
	if os.Getenv("DATABASE_SYSTEM") == "mongo" {
		return &MongoBasedCredentialsStore{}
	}

	return nil
}
