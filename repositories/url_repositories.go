package repositories

import (
	"context"

	"url-shortner/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type URLRepository struct {
	Collection *mongo.Collection
}

func NewURLRepository(
	db *mongo.Database,
) *URLRepository {

	return &URLRepository{
		Collection: db.Collection("urls"),
	}
}

func (r *URLRepository) Create(
	url models.URL,
) error {

	_, err := r.Collection.InsertOne(
		context.Background(),
		url,
	)

	return err
}

func (r *URLRepository) FindByCode(
	code string,
) (*models.URL, error) {

	var url models.URL

	err := r.Collection.FindOne(
		context.Background(),
		bson.M{
			"short_code": code,
		},
	).Decode(&url)

	if err != nil {
		return nil, err
	}

	return &url, nil
}

func (r *URLRepository) GetRecent() (
	[]models.URL,
	error,
) {

	cursor, err := r.Collection.Find(
		context.Background(),
		bson.M{},
	)

	if err != nil {
		return nil, err
	}

	var urls []models.URL

	err = cursor.All(
		context.Background(),
		&urls,
	)

	return urls, err
}

func (r *URLRepository) IncrementClicks(
	code string,
) error {

	_, err := r.Collection.UpdateOne(
		context.Background(),
		bson.M{
			"short_code": code,
		},
		bson.M{
			"$inc": bson.M{
				"clicks": 1,
			},
		},
	)

	return err
}
