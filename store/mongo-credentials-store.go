package store

import (
	"context"
	"errors"
	"time"

	"acoprof/auth"
	"acoprof/database"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const credentialsCollection = "credentials"

type MongoCredentialsStore struct{}

var _ CredentialsStore = (*MongoCredentialsStore)(nil)

func NewMongoCredentialsStore() *MongoCredentialsStore {
	return &MongoCredentialsStore{}
}

func (m *MongoCredentialsStore) SaveCredentials(creds *auth.Credentials) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.GetMongoDBConnection()
	if err != nil {
		return err
	}

	_, err = db.Collection(credentialsCollection).InsertOne(ctx, creds)
	return err
}

func (m *MongoCredentialsStore) GetCredentialsByUsernameAndPassword(username string, password string) (*auth.Credentials, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.GetMongoDBConnection()
	if err != nil {
		return nil, err
	}

	filter := bson.M{"username": username, "password": password}
	var creds auth.Credentials
	if err := db.Collection(credentialsCollection).FindOne(ctx, filter).Decode(&creds); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	return &creds, nil
}
