package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"webhooker_github/internal/github"
)

type PushPayload struct {
	Repository struct {
		Name string `json:"name"`
	} `json:"repository"`

	Pusher struct {
		Name string `json:"name"`
	} `json:"pusher"`

	Commits []struct{} `json:"commits"`
}

type PushEvent struct {
	DeliveryID   string
	Repository   string
	Pusher       string
	CommitsCount int
}
type WebhookHandler struct {
	PushQueue chan PushEvent
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	reqBody, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if len(reqBody) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	signature := r.Header.Get("X-Hub-Signature-256")
	if signature == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	secret := os.Getenv("GITHUB_WEBHOOK_SECRET")
	if secret == "" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if !github.VerifySignature(secret, reqBody, signature) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	gitEvent := r.Header.Get("X-GitHub-Event")
	deliveryID := r.Header.Get("X-GitHub-Delivery")

	if deliveryID == "" {
		deliveryID = "unknown"
	}
	log.Printf("webhook received: delivery=%s event=%s", deliveryID, gitEvent)

	switch gitEvent {
	case "ping":
		w.WriteHeader(http.StatusOK)
	case "push":
		var payload PushPayload
		if err := json.Unmarshal(reqBody, &payload); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		repository := payload.Repository.Name
		pusher := payload.Pusher.Name
		commitCount := len(payload.Commits)

		event := PushEvent{
			DeliveryID:   deliveryID,
			Repository:   repository,
			Pusher:       pusher,
			CommitsCount: commitCount}

		h.PushQueue <- event

		log.Printf("webhook enqueued: delivery=%s repo=%s commits=%d",
			deliveryID, repository, commitCount)

		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusAccepted)
	}

}
