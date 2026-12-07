package main

import (
	"testing"

	"go.uber.org/zap"
)

func TestEverySubscriberGetsEachReply(t *testing.T) {
	hub := newHub[*postReply](zap.NewNop(), "StreamPostReply")
	a, unsubscribeA := hub.subscribe()
	b, unsubscribeB := hub.subscribe()
	defer unsubscribeA()
	defer unsubscribeB()

	hub.publish(&postReply{NewPostID: "1"})

	for name, ch := range map[string]<-chan *postReply{"a": a, "b": b} {
		select {
		case r := <-ch:
			if r.NewPostID != "1" {
				t.Errorf("%s got %+v", name, r)
			}
		default:
			t.Errorf("%s got nothing", name)
		}
	}
}

func TestRepliesAreNotKeptWithoutSubscribers(t *testing.T) {
	hub := newHub[*postReply](zap.NewNop(), "StreamPostReply")
	hub.publish(&postReply{NewPostID: "1"})

	ch, unsubscribe := hub.subscribe()
	defer unsubscribe()
	select {
	case r := <-ch:
		t.Errorf("a new subscriber got an old reply: %+v", r)
	default:
	}
}

func TestPublishDoesNotBlockOnASlowSubscriber(t *testing.T) {
	hub := newHub[*postReply](zap.NewNop(), "StreamPostReply")
	_, unsubscribe := hub.subscribe()
	defer unsubscribe()

	for i := 0; i < subscriberBuffer*2; i++ {
		hub.publish(&postReply{})
	}
}

func TestUnsubscribedChannelGetsNothing(t *testing.T) {
	hub := newHub[*postReply](zap.NewNop(), "StreamPostReply")
	ch, unsubscribe := hub.subscribe()
	unsubscribe()
	hub.publish(&postReply{NewPostID: "1"})

	select {
	case r := <-ch:
		t.Errorf("got %+v after unsubscribing", r)
	default:
	}
}
