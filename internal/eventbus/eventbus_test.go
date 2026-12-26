package eventbus_test

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"

	"jijabot/internal/eventbus"
)

const waitTimeout = 100 * time.Millisecond

var (
	_ eventbus.Publisher  = (*eventbus.EventBus)(nil)
	_ eventbus.Subscriber = (*eventbus.EventBus)(nil)
	_ eventbus.Bus        = (*eventbus.EventBus)(nil)
)

func TestEventBus_Publish_DeliversToSubscriber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		event eventbus.Event
	}{
		{
			name:  "message with payload",
			event: eventbus.Event{Type: eventbus.EventMessage, Payload: eventbus.MessagePayload{User: "foo", UserID: "bar", Text: "baz"}},
		},
		{
			name:  "message without payload",
			event: eventbus.Event{Type: eventbus.EventMessage},
		},
		{
			name:  "join with nil payload",
			event: eventbus.Event{Type: eventbus.EventJoin},
		},
		{
			name:  "connected with nil payload",
			event: eventbus.Event{Type: eventbus.EventConnected},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			bus := eventbus.NewEventBus()
			received := make(chan eventbus.Event, 1)

			bus.Subscribe(tt.event.Type, func(_ context.Context, e eventbus.Event) {
				received <- e
			})

			bus.Publish(context.Background(), tt.event)

			select {
			case got := <-received:
				if got.Type != tt.event.Type {
					t.Errorf("event type mismatch: got %v, want %v", got.Type, tt.event.Type)
				}

				if !reflect.DeepEqual(got.Payload, tt.event.Payload) {
					t.Errorf("event payload mismatch: got %+v, want %+v", got.Payload, tt.event.Payload)
				}
			case <-time.After(waitTimeout):
				t.Fatal("timed out waiting for event to be received")
			}
		})
	}
}

func TestEventBus_Publish_MultipleSubscribersAllInvoked(t *testing.T) {
	t.Parallel()

	const subscriberCount = 3

	bus := eventbus.NewEventBus()

	want := eventbus.Event{
		Type:    eventbus.EventMessage,
		Payload: eventbus.MessagePayload{User: "foo", UserID: "bar", Text: "baz"},
	}

	received := make(chan eventbus.Event, subscriberCount)

	for range subscriberCount {
		bus.Subscribe(eventbus.EventMessage, func(_ context.Context, e eventbus.Event) {
			received <- e
		})
	}

	bus.Publish(context.Background(), want)

	for i := range subscriberCount {
		select {
		case got := <-received:
			if got != want {
				t.Errorf("event mismatch for subscriber %d: got %+v, want %+v", i, got, want)
			}
		case <-time.After(waitTimeout):
			t.Fatalf("timed out waiting for event by subscriber %d", i)
		}
	}
}

func TestEventBus_Publish_OnlyDeliversToMatchingSubscribers(t *testing.T) {
	t.Parallel()

	bus := eventbus.NewEventBus()

	messageReceived := make(chan eventbus.Event, 1)
	joinReceived := make(chan eventbus.Event, 1)

	bus.Subscribe(eventbus.EventMessage, func(_ context.Context, e eventbus.Event) {
		messageReceived <- e
	})
	bus.Subscribe(eventbus.EventJoin, func(_ context.Context, e eventbus.Event) {
		joinReceived <- e
	})

	want := eventbus.Event{
		Type:    eventbus.EventMessage,
		Payload: eventbus.MessagePayload{User: "foo", UserID: "bar", Text: "baz"},
	}

	bus.Publish(context.Background(), want)

	select {
	case got := <-messageReceived:
		if got != want {
			t.Errorf("event mismatch: got %+v, want %+v", got, want)
		}
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for event to be received")
	}

	select {
	case got := <-joinReceived:
		t.Errorf("non-matching subscriber received event: got %+v, want none", got)
	case <-time.After(waitTimeout):
	}
}

type contextKey string

const userContextKey contextKey = "user"

func TestEventBus_Publish_PropagatesContext(t *testing.T) {
	t.Parallel()

	bus := eventbus.NewEventBus()

	type observed struct {
		value string
		ok    bool
	}

	observedReceived := make(chan observed, 1)

	ctx := context.WithValue(context.Background(), userContextKey, "bar")

	bus.Subscribe(eventbus.EventMessage, func(ctx context.Context, _ eventbus.Event) {
		user, ok := ctx.Value(userContextKey).(string)
		observedReceived <- observed{value: user, ok: ok}
	})

	bus.Publish(ctx, eventbus.Event{Type: eventbus.EventMessage})

	select {
	case got := <-observedReceived:
		if !got.ok {
			t.Fatal("handler did not receive context value")
		}

		if got.value != "bar" {
			t.Errorf("context value mismatch: got %q, want %q", got.value, "bar")
		}
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for event to be received")
	}
}

func TestEventBus_Subscribe_DoesNotReceivePastEvents(t *testing.T) {
	t.Parallel()

	bus := eventbus.NewEventBus()

	bus.Publish(context.Background(), eventbus.Event{
		Type:    eventbus.EventMessage,
		Payload: eventbus.MessagePayload{Text: "past"},
	})

	received := make(chan eventbus.Event, 1)
	bus.Subscribe(eventbus.EventMessage, func(_ context.Context, e eventbus.Event) {
		received <- e
	})

	select {
	case got := <-received:
		t.Errorf("subscriber received past event: got %+v, want none", got)
	case <-time.After(waitTimeout):
	}

	want := eventbus.Event{
		Type:    eventbus.EventMessage,
		Payload: eventbus.MessagePayload{Text: "future"},
	}

	bus.Publish(context.Background(), want)

	select {
	case got := <-received:
		if got != want {
			t.Errorf("event mismatch: got %+v, want %+v", got, want)
		}
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for future event to be received")
	}
}

func TestEventBus_ConcurrentSubscribeAndPublish(t *testing.T) {
	t.Parallel()

	const goroutines = 50

	bus := eventbus.NewEventBus()

	received := make(chan eventbus.Event, 1)
	bus.Subscribe(eventbus.EventMessage, func(_ context.Context, e eventbus.Event) {
		received <- e
	})

	var wg sync.WaitGroup

	for range goroutines {
		wg.Add(2)

		go func() {
			defer wg.Done()
			bus.Subscribe(eventbus.EventJoin, func(context.Context, eventbus.Event) {})
		}()

		go func() {
			defer wg.Done()
			bus.Publish(context.Background(), eventbus.Event{Type: eventbus.EventJoin})
		}()
	}

	wg.Wait()

	want := eventbus.Event{
		Type:    eventbus.EventMessage,
		Payload: eventbus.MessagePayload{Text: "after"},
	}

	bus.Publish(context.Background(), want)

	select {
	case got := <-received:
		if got != want {
			t.Errorf("event mismatch: got %+v, want %+v", got, want)
		}
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for event to be received")
	}
}
