package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Click struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ShortCode string             `bson:"short_code"`
	IPAddress string             `bson:"ip_address"`
	UserAgent string             `bson:"user_agent"`
	CreatedAt time.Time          `bson:"created_at"`
}
