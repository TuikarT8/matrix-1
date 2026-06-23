package database

import (
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	mongoClient *mongo.Client
	mongoDB     *mongo.Database
	mongoOnce   sync.Once
)

func InitMongoDB() error {
	var initErr error
	mongoOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
		if err != nil {
			initErr = err
			return
		}

		if err = client.Ping(ctx, nil); err != nil {
			initErr = err
			return
		}

		mongoClient = client
		mongoDB = client.Database("acoprof")
	})

	return initErr
}

func GetMongoDBConnection() (*mongo.Database, error) {
	if mongoDB == nil {
		if err := InitMongoDB(); err != nil {
			return nil, err
		}
	}

	return mongoDB, nil
}
