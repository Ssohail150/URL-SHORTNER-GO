package repositories

import (
	"context"

	"url-shortner/models"

	"go.mongodb.org/mongo-driver/mongo"
)

type ClickRepository struct {
	Collection *mongo.Collection
}

func NewClickRepository(
	db *mongo.Database,
) *ClickRepository {

	return &ClickRepository{
		Collection: db.Collection("clicks"),
	}
}

func (r *ClickRepository) Create(
	click models.Click,
) error {

	_, err := r.Collection.InsertOne(
		context.Background(),
		click,
	)

	return err
}
