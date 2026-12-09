package services

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"live-polling-backend/models"
)

type Results struct {
	PollID string `json:"pollId"`
	Counts []int  `json:"counts"`
	Total  int    `json:"total"`
}

type ResultsService struct {
	rdb   *redis.Client
	votes *mongo.Collection
}

func NewResultsService(rdb *redis.Client, db *mongo.Database) *ResultsService {
	return &ResultsService{rdb: rdb, votes: db.Collection("votes")}
}

func countsKey(id bson.ObjectID) string { return "poll:" + id.Hex() + ":counts" }

// Channel is the Redis pub/sub channel that carries live updates for a poll.
func Channel(id bson.ObjectID) string { return "poll:" + id.Hex() + ":updates" }

// ClosedChannel carries the one-time "this poll was closed" message.
func ClosedChannel(id bson.ObjectID) string { return "poll:" + id.Hex() + ":closed" }

// PublishClosed tells every viewer of a poll that voting has ended.
func (s *ResultsService) PublishClosed(ctx context.Context, id bson.ObjectID) error {
	return s.rdb.Publish(ctx, ClosedChannel(id), `{"closed":true}`).Err()
}

// Increments a counter only if the counts hash already exists.
// Running it as a Lua script makes the check and increment one atomic step.
var incrIfExists = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then
  redis.call('HINCRBY', KEYS[1], ARGV[1], 1)
  return 1
end
return 0
`)

// RecordVote bumps the live counter and publishes the new totals.
// The vote must already be saved in MongoDB.
func (s *ResultsService) RecordVote(ctx context.Context, poll models.Poll, optionIndex int) (Results, error) {
	if err := incrIfExists.Run(ctx, s.rdb, []string{countsKey(poll.ID)}, optionIndex).Err(); err != nil {
		return Results{}, err
	}

	// If the counter did not exist, Get rebuilds it from MongoDB.
	res, err := s.Get(ctx, poll)
	if err != nil {
		return Results{}, err
	}

	payload, err := json.Marshal(res)
	if err != nil {
		return res, err
	}
	return res, s.rdb.Publish(ctx, Channel(poll.ID), payload).Err()
}

// Get reads the live counts from Redis, rebuilding them from MongoDB if missing.
func (s *ResultsService) Get(ctx context.Context, poll models.Poll) (Results, error) {
	key := countsKey(poll.ID)

	counts, err := s.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return Results{}, err
	}
	if len(counts) == 0 {
		if err := s.rebuild(ctx, poll); err != nil {
			return Results{}, err
		}
		if counts, err = s.rdb.HGetAll(ctx, key).Result(); err != nil {
			return Results{}, err
		}
	}

	res := Results{PollID: poll.ID.Hex(), Counts: make([]int, len(poll.Options))}
	for i := range poll.Options {
		n, _ := strconv.Atoi(counts[strconv.Itoa(i)])
		res.Counts[i] = n
		res.Total += n
	}
	return res, nil
}

// rebuild recounts votes from MongoDB (the permanent record) into Redis.
func (s *ResultsService) rebuild(ctx context.Context, poll models.Poll) error {
	fields := make(map[string]any, len(poll.Options))
	for _, opt := range poll.Options {
		n, err := s.votes.CountDocuments(ctx, bson.M{"pollId": poll.ID, "optionIndex": opt.Index})
		if err != nil {
			return err
		}
		fields[strconv.Itoa(opt.Index)] = n
	}
	return s.rdb.HSet(ctx, countsKey(poll.ID), fields).Err()
}

// Subscribe listens to a poll's live updates and its closed notification.
func (s *ResultsService) Subscribe(ctx context.Context, id bson.ObjectID) (*redis.PubSub, error) {
	ps := s.rdb.Subscribe(ctx, Channel(id), ClosedChannel(id))
	// Redis sends one confirmation per channel; wait for both.
	for i := 0; i < 2; i++ {
		if _, err := ps.Receive(ctx); err != nil {
			ps.Close()
			return nil, err
		}
	}
	return ps, nil
}