package queue_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/queue"
)

func TestProgressBroker_LateSubscriberGetsLastEvent(t *testing.T) {
	broker := queue.NewProgressBroker()
	broker.Publish(queue.ProgressEvent{JobID: "job", Status: "analyzing", PagesCrawled: 140,
		PageIssues: []queue.PageIssue{{RuleKey: "title_length"}}})

	channel := broker.Subscribe("job")
	defer broker.Unsubscribe("job", channel)

	select {
	case event := <-channel:
		if event.Status != "analyzing" || event.PagesCrawled != 140 {
			t.Fatalf("unexpected replay: %+v", event)
		}
		if len(event.PageIssues) != 0 {
			t.Fatalf("replay must not repeat page issues, got %d", len(event.PageIssues))
		}
	default:
		t.Fatal("late subscriber received no replay of the last event")
	}
}

func TestProgressBroker_TerminalEventSurvivesFullBuffer(t *testing.T) {
	broker := queue.NewProgressBroker()
	channel := broker.Subscribe("job")
	defer broker.Unsubscribe("job", channel)

	for i := 0; i < 150; i++ { // more than the channel buffer
		broker.Publish(queue.ProgressEvent{JobID: "job", Status: "crawling", PagesCrawled: i})
	}
	broker.Publish(queue.ProgressEvent{JobID: "job", Status: "completed"})

	var last queue.ProgressEvent
	for {
		select {
		case event := <-channel:
			last = event
			continue
		default:
		}
		break
	}
	if last.Status != "completed" {
		t.Fatalf("final event was dropped, last status %q", last.Status)
	}
}
