package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MediaBerita struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ImageURL  string             `bson:"image_url" json:"image_url"`
	Deskripsi string             `bson:"deskripsi,omitempty" json:"deskripsi,omitempty"`
}
