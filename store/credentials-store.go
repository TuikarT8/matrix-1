package store

import (
	"acoprof/types"
)

type CredentialsStore interface {
	SaveCredentials(creds *types.Credentials) error
	GetCredentialsByUsernameAndPassword(username string, password string) (*types.Credentials, error)
}
