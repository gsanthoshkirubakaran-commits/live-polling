package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Vote struct {
	ID          bson.ObjectID `bson:"_id,omitempty"`
	PollID      bson.ObjectID `bson:"pollId"`
	OptionIndex int           `bson:"optionIndex"`
	VoterID     string        `bson:"voterId"`
	CreatedAt   time.Time     `bson:"createdAt"`
}