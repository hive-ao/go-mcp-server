// @author Seok Kyun. Choi.
// @since 2026-07-09
package notify

import (
	"testing"
	"time"
)

func TestBroadcastWakesSubscriber(t *testing.T) {
	n := New()
	ch, cancel := n.Subscribe()
	defer cancel()

	done := make(chan struct{})
	go func() {
		<-ch
		close(done)
	}()

	n.Broadcast()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("subscriber was not woken up by Broadcast")
	}
}

func TestCancelWithoutBroadcastDoesNotBlock(t *testing.T) {
	n := New()
	_, cancel := n.Subscribe()
	cancel()
}

func TestBroadcastAfterCancelIsNoop(t *testing.T) {
	n := New()
	ch, cancel := n.Subscribe()
	cancel()
	n.Broadcast()

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("channel should be closed, not carrying a value")
		}
	default:
		t.Fatal("channel should already be closed after cancel")
	}
}

func TestSubscribersAreIndependent(t *testing.T) {
	n := New()
	ch1, cancel1 := n.Subscribe()
	defer cancel1()
	ch2, cancel2 := n.Subscribe()
	defer cancel2()

	n.Broadcast()

	for _, ch := range []<-chan struct{}{ch1, ch2} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("subscriber was not woken up by Broadcast")
		}
	}
}
