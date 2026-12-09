package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"live-polling-backend/services"
)

// Stream keeps a connection open and pushes live results to the browser.
func (h *VoteHandler) Stream(c *gin.Context) {
	reqCtx := c.Request.Context() // cancelled automatically when the browser disconnects

	poll, ok := h.loadPoll(c, reqCtx)
	if !ok {
		return
	}

	// Subscribe BEFORE reading the current counts, so no vote can slip in between.
	sub, err := h.results.Subscribe(reqCtx, poll.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not start live stream"})
		return
	}
	defer sub.Close()

	initial, err := h.results.Get(reqCtx, poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load results"})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // stops proxies from holding back the stream
	c.Status(http.StatusOK)

	send := func(event string, data []byte) bool {
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return false
		}
		c.Writer.Flush()
		return true
	}

	payload, _ := json.Marshal(initial)
	if !send("results", payload) {
		return
	}

	closedChannel := services.ClosedChannel(poll.ID)
	updates := sub.Channel()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-reqCtx.Done():
			return
		case msg, open := <-updates:
			if !open {
				return
			}
			event := "results"
			if msg.Channel == closedChannel {
				event = "closed"
			}
			if !send(event, []byte(msg.Payload)) {
				return
			}
		case <-heartbeat.C:
			// A comment line keeps the connection alive through idle periods.
			if _, err := fmt.Fprint(c.Writer, ": ping\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		}
	}
}