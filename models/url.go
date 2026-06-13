package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type URL struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	OriginalURL string             `bson:"original_url" json:"original_url"`
	ShortCode   string             `bson:"short_code" json:"short_code"`
	Clicks      int                `bson:"clicks" json:"clicks"`
	QRCode      string             `bson:"qr_code" json:"qr_code"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}
