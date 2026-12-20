package entities

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Category struct {
	Id      primitive.ObjectID `bson:"_id" json:"id"`
	Name    string             `bson:"name" json:"name"`
	Value   string             `bson:"value" json:"value"`
	Status  string             `bson:"status" json:"status"`
	Default bool               `bson:"default" json:"default"`
	// Not omitempty: the app reads description as a string, and a category
	// stored before these fields existed answers "" and false.
	Description          string    `bson:"description" json:"description"`
	RequireCustomerOrder bool      `bson:"requireCustomerOrder" json:"requireCustomerOrder"`
	CreatedBy            string    `bson:"createdBy" json:"-"`
	CreatedDate          time.Time `bson:"createdDate" json:"createdDate"`
	UpdatedBy            string    `bson:"updatedBy" json:"-"`
	UpdatedDate          time.Time `bson:"updatedDate" json:"-"`
}
