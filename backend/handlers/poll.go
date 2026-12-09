package handlers

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"live-polling-backend/models"
	"live-polling-backend/services"
)

type PollHandler struct {
	polls   *mongo.Collection
	results *services.ResultsService
}

func NewPollHandler(db *mongo.Database, results *services.ResultsService) *PollHandler {
	return &PollHandler{polls: db.Collection("polls"), results: results}
}

type createPollRequest struct {
	Question string     `json:"question" binding:"required,min=3,max=200"`
	Options  []string   `json:"options" binding:"required,min=2,max=10"`
	ClosesAt *time.Time `json:"closesAt"`
}

func (h *PollHandler) Create(c *gin.Context) {
	var req createPollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question (3-200 chars) and 2-10 options are required"})
		return
	}

	// Clean and validate options: trimmed, 1-100 chars, no duplicates.
	seen := map[string]bool{}
	options := make([]models.Option, 0, len(req.Options))
	for _, raw := range req.Options {
		text := strings.TrimSpace(raw)
		if len(text) < 1 || len(text) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "each option must be 1-100 characters"})
			return
		}
		key := strings.ToLower(text)
		if seen[key] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "options must be unique"})
			return
		}
		seen[key] = true
		options = append(options, models.Option{Index: len(options), Text: text})
	}

	if req.ClosesAt != nil && !req.ClosesAt.After(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "closing time must be in the future"})
		return
	}

	ownerID, err := bson.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}

	poll := models.Poll{
		Question:  strings.TrimSpace(req.Question),
		Options:   options,
		OwnerID:   ownerID,
		ClosesAt:  req.ClosesAt,
		CreatedAt: time.Now(),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.polls.InsertOne(ctx, poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create poll"})
		return
	}
	poll.ID = res.InsertedID.(bson.ObjectID)
	poll.ComputeOpen()
	c.JSON(http.StatusCreated, poll)
}

// Get is public: anyone with the link can load a poll.
func (h *PollHandler) Get(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll models.Poll
	err = h.polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll)
	if err == mongo.ErrNoDocuments {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load poll"})
		return
	}
	poll.ComputeOpen()
	c.JSON(http.StatusOK, poll)
}

// ListMine returns only the polls created by the logged-in user.
func (h *PollHandler) ListMine(c *gin.Context) {
	ownerID, err := bson.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	cursor, err := h.polls.Find(ctx, bson.M{"ownerId": ownerID},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load polls"})
		return
	}

	polls := []models.Poll{}
	if err := cursor.All(ctx, &polls); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load polls"})
		return
	}
	for i := range polls {
		polls[i].ComputeOpen()
	}
	c.JSON(http.StatusOK, polls)
}

// Close lets the owner stop voting early. Only the owner's poll can match.
func (h *PollHandler) Close(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}
	ownerID, err := bson.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.polls.UpdateOne(ctx,
		bson.M{"_id": id, "ownerId": ownerID},
		bson.M{"$set": bson.M{"closed": true}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not close poll"})
		return
	}
	if res.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	// Tell everyone watching. The poll is already closed in MongoDB, so a
	// failed notification is logged rather than treated as an error.
	if err := h.results.PublishClosed(ctx, id); err != nil {
		log.Printf("could not publish close for poll %s: %v", id.Hex(), err)
	}
	c.JSON(http.StatusOK, gin.H{"closed": true})
}