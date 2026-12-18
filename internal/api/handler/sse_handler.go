package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/booltools/booltools-seo-crawler/internal/application/usecase"
)

type SSEHandler struct {
	getProgress *usecase.GetProgressUseCase
}

func NewSSEHandler(getProgress *usecase.GetProgressUseCase) *SSEHandler {
	return &SSEHandler{getProgress: getProgress}
}

func (h *SSEHandler) StreamProgress(writer http.ResponseWriter, request *http.Request) {
	jobID := chi.URLParam(request, "id")
	if _, parseError := uuid.Parse(jobID); parseError != nil {
		http.Error(writer, "Invalid job ID format", http.StatusBadRequest)
		return
	}

	flusher, ok := writer.(http.Flusher)
	if !ok {
		http.Error(writer, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	writer.Header().Set("X-Accel-Buffering", "no")

	eventChannel := h.getProgress.Subscribe(jobID)
	defer h.getProgress.Unsubscribe(jobID, eventChannel)

	ctx := request.Context()
	// Open the stream right away (proxies otherwise may hold headers until the first event).
	writer.WriteHeader(http.StatusOK)
	flusher.Flush()

	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			// A named event (not an SSE comment) so the browser can see it and
			// knows the connection is alive during long phases without progress.
			fmt.Fprintf(writer, "event: heartbeat\ndata: {}\n\n")
			flusher.Flush()
		case event, ok := <-eventChannel:
			if !ok {
				return
			}

			data, err := json.Marshal(event)
			if err != nil {
				continue
			}

			fmt.Fprintf(writer, "data: %s\n\n", data)
			flusher.Flush()

			if event.IsTerminal() {
				return
			}
		}
	}
}
