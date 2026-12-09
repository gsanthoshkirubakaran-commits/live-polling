package handlers

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"live-polling-backend/models"
	"live-polling-backend/services"
)

var voterIDPattern = regexp.MustCompile(`^[a-zA-Z0-9-]{16,64}$`)

type VoteHandler struct {
	polls   *mongo.Collection
	votes   *mongo.Collection
	results *services.ResultsService
}

func NewVoteHandler(db *mongo.Database, results *services.ResultsService) *VoteHandler {
	return &VoteHandler{
		polls:   db.Collection("polls"),
		votes:   db.Collection("votes"),
		results: results,
	}
}

type voteRequest struct {
	OptionIndex *int `json:"optionIndex" binding:"required"`
}

// loadPoll fetches a poll by the :id URL parameter, or writes a 404.
func (h *VoteHandler) loadPoll(c *gin.Context, ctx context.Context) (models.Poll, bool) {
	var poll models.Poll
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return poll, false
	}
	err = h.polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll)
	if err == mongo.ErrNoDocuments {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return poll, false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load poll"})
		return poll, false
	}
	poll.ComputeOpen()
	return poll, true
}

func (h *VoteHandler) Vote(c *gin.Context) {
	voterID := c.GetHeader("X-Voter-ID")
	if !voterIDPattern.MatchString(voterID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing or invalid X-Voter-ID header"})
		return
	}

	var req voteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "optionIndex is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	poll, ok := h.loadPoll(c, ctx)
	if !ok {
		return
	}
	if !poll.IsOpen {
		c.JSON(http.StatusForbidden, gin.H{"error": "this poll is closed"})
		return
	}
	if *req.OptionIndex < 0 || *req.OptionIndex >= len(poll.Options) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid option"})
		return
	}

	_, err := h.votes.InsertOne(ctx, models.Vote{
		PollID:      poll.ID,
		OptionIndex: *req.OptionIndex,
		VoterID:     voterID,
		CreatedAt:   time.Now(),
	})
	if mongo.IsDuplicateKeyError(err) {
		c.JSON(http.StatusConflict, gin.H{"error": "you have already voted on this poll"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record vote"})
		return
	}

	res, err := h.results.RecordVote(ctx, poll, *req.OptionIndex)
	if err != nil {
		// The vote is safely saved in MongoDB; Redis can be rebuilt from it.
		log.Printf("redis update failed for poll %s: %v", poll.ID.Hex(), err)
		c.JSON(http.StatusOK, gin.H{"voted": true})
		return
	}
	c.JSON(http.StatusOK, gin.H{"voted": true, "results": res})
}

func (h *VoteHandler) Results(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	poll, ok := h.loadPoll(c, ctx)
	if !ok {
		return
	}
	res, err := h.results.Get(ctx, poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load results"})
		return
	}
	c.JSON(http.StatusOK, res)
}