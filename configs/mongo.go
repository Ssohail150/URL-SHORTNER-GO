package configs

import (
	"context"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectDB() error {

	_ = godotenv.Load()

	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")

	client, err := mongo.Connect(
		context.Background(),
		options.Client().ApplyURI(mongoURI),
	)

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	err = client.Ping(ctx, nil)

	if err != nil {
		return err
	}

	DB = client.Database(dbName)

	collection := DB.Collection("urls")

	index := mongo.IndexModel{
		Keys: bson.M{
			"short_code": 1,
		},
		Options: options.Index().SetUnique(true),
	}

	_, err = collection.Indexes().
		CreateOne(context.Background(), index)

	return err
}
