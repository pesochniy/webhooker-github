package workers

import (
	"encoding/json"
	"log"
	"os"
	"webhooker_github/internal/handler"
)

func PushWorker(queue <-chan handler.PushEvent) {
	file, err := os.OpenFile(
		"push_events.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return
	}

	processed := make(map[string]struct{})
	for event := range queue {
		if _, exist := processed[event.DeliveryID]; exist {
			log.Printf("duplicate webhook ignored: delivery=%s", event.DeliveryID)
			continue
		}
		processed[event.DeliveryID] = struct{}{}
		json.NewEncoder(file).Encode(event)

		log.Printf("webhook processed: delivery=%s repository=%s pusher=%s commits=%d",
			event.DeliveryID, event.Repository, event.Pusher, event.CommitsCount)

	}
}
