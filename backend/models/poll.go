package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Option struct {
	Index int    `bson:"index" json:"index"`
	Text  string `bson:"text" json:"text"`
}

type Poll struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Question  string        `bson:"question" json:"question"`
	Options   []Option      `bson:"options" json:"options"`
	OwnerID   bson.ObjectID `bson:"ownerId" json:"ownerId"`
	ClosesAt  *time.Time    `bson:"closesAt,omitempty" json:"closesAt,omitempty"`
	Closed    bool          `bson:"closed" json:"closed"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
	IsOpen    bool          `bson:"-" json:"isOpen"`
}

// ComputeOpen works out whether voting is currently allowed.
func (p *Poll) ComputeOpen() {
	p.IsOpen = !p.Closed && (p.ClosesAt == nil || time.Now().Before(*p.ClosesAt))
}