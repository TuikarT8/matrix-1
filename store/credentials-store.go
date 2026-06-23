package store

import "acoprof/auth"

type CredentialsStore interface {
	SaveCredentials(creds *auth.Credentials) error
	GetCredentialsByUsernameAndPassword(username string, password string) (*auth.Credentials, error)
}
