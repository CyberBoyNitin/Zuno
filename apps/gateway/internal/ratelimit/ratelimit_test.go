package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestAllowWindow(t *testing.T) {
	l := New(nil)
	key := "signup:203.0.113.10"
	for i := 0; i < 2; i++ {
		if !l.AllowWindow(context.Background(), key, 2, time.Hour) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if l.AllowWindow(context.Background(), key, 2, time.Hour) {
		t.Fatal("third request should be rejected")
	}
}

func TestAllowWindowZeroLimitIsUnlimited(t *testing.T) {
	l := New(nil)
	for i := 0; i < 10; i++ {
		if !l.AllowWindow(context.Background(), "signup:open", 0, time.Hour) {
			t.Fatal("zero limit should be unlimited")
		}
	}
}
