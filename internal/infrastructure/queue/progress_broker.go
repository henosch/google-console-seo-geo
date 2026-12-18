package queue

import (
	"sync"
	"time"
)

// terminalEventRetention is how long the final event of a job stays replayable,
// so a client that (re)connects just after completion still learns the outcome.
const terminalEventRetention = 10 * time.Minute

type PageIssue struct {
	RuleKey  string `json:"ruleKey"`
	Severity string `json:"severity"`
	Result   string `json:"result"`
	Message  string `json:"message"`
	Details  string `json:"details,omitempty"`
}

type ProgressEvent struct {
	JobID           string      `json:"jobId"`
	Status          string      `json:"status"`
	PagesCrawled    int         `json:"pagesCrawled"`
	TotalDiscovered int         `json:"totalDiscovered"`
	IssuesFound     int         `json:"issuesFound"`
	CurrentURL      string      `json:"currentUrl,omitempty"`
	Message         string      `json:"message,omitempty"`
	PageIssues      []PageIssue `json:"pageIssues,omitempty"`
	// Site-level analysis progress (work units, mostly HTTP checks).
	AnalysisDone  int `json:"analysisDone,omitempty"`
	AnalysisTotal int `json:"analysisTotal,omitempty"`
}

func (e ProgressEvent) IsTerminal() bool {
	return e.Status == "completed" || e.Status == "failed"
}

type ProgressBroker struct {
	subscribers map[string][]chan ProgressEvent
	lastEvents  map[string]ProgressEvent
	mutex       sync.RWMutex
}

func NewProgressBroker() *ProgressBroker {
	return &ProgressBroker{
		subscribers: make(map[string][]chan ProgressEvent),
		lastEvents:  make(map[string]ProgressEvent),
	}
}

func (b *ProgressBroker) Subscribe(jobID string) chan ProgressEvent {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	channel := make(chan ProgressEvent, 100)
	// Replay the latest known state so late or reconnecting clients are not left waiting.
	if last, ok := b.lastEvents[jobID]; ok {
		replay := last
		replay.PageIssues = nil
		channel <- replay
	}
	b.subscribers[jobID] = append(b.subscribers[jobID], channel)
	return channel
}

func (b *ProgressBroker) Unsubscribe(jobID string, channel chan ProgressEvent) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	channels := b.subscribers[jobID]
	for i, subscribedChannel := range channels {
		if subscribedChannel == channel {
			b.subscribers[jobID] = append(channels[:i], channels[i+1:]...)
			close(channel)
			break
		}
	}

	if len(b.subscribers[jobID]) == 0 {
		delete(b.subscribers, jobID)
	}
}

func (b *ProgressBroker) Publish(event ProgressEvent) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.lastEvents[event.JobID] = event
	if event.IsTerminal() {
		jobID := event.JobID
		time.AfterFunc(terminalEventRetention, func() {
			b.mutex.Lock()
			defer b.mutex.Unlock()
			if last, ok := b.lastEvents[jobID]; ok && last.IsTerminal() {
				delete(b.lastEvents, jobID)
			}
		})
	}

	channels := b.subscribers[event.JobID]
	for _, channel := range channels {
		select {
		case channel <- event:
			continue
		default:
		}
		if !event.IsTerminal() {
			continue // slow client: dropping an intermediate update is fine
		}
		// Never lose the final event: make room by discarding the oldest update.
		select {
		case <-channel:
		default:
		}
		select {
		case channel <- event:
		default:
		}
	}
}
