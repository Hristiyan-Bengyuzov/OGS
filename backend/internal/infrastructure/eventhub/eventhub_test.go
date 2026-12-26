package eventhub

import (
	"bytes"
	"strings"
	"testing"

	"ogs/internal/dashboard"
)

func TestPartsRoundTrip(t *testing.T) {
	for name, payload := range map[string][]byte{
		"empty":     {},
		"small":     []byte(`{"name":"stats"}`),
		"exact":     bytes.Repeat([]byte("a"), maxPartBytes),
		"large":     bytes.Repeat([]byte("a"), 3*maxPartBytes+1),
		"multibyte": []byte(strings.Repeat("ж", maxPartBytes)),
	} {
		t.Run(name, func(t *testing.T) {
			var a assembler
			seen := map[string]bool{}
			parts := split(payload)
			for i, part := range parts {
				if len(part) >= 8000 {
					t.Fatalf("part has %d bytes, more than postgres sends", len(part))
				}
				if seen[part] {
					t.Fatal("two parts are equal, postgres would drop one")
				}
				seen[part] = true
				got, complete, err := a.add(part)
				if err != nil {
					t.Fatal(err)
				}
				if last := i == len(parts)-1; complete != last {
					t.Fatalf("part %d of %d: complete is %v", i+1, len(parts), complete)
				}
				if complete && !bytes.Equal(got, payload) {
					t.Error("the payload changed")
				}
			}
		})
	}
}

func TestAssemblerRecoversFromALostPart(t *testing.T) {
	var a assembler
	parts := split(bytes.Repeat([]byte("a"), 2*maxPartBytes))
	if _, _, err := a.add(parts[1]); err == nil {
		t.Error("a payload without its start was accepted")
	}
	if _, _, err := a.add("nonsense"); err == nil {
		t.Error("nonsense was accepted")
	}
	if _, complete, err := a.add(split([]byte("ok"))[0]); err != nil || !complete {
		t.Errorf("the next payload was not read: %v", err)
	}
}

func TestHub(t *testing.T) {
	hub := New()
	first, unsubscribe := hub.Subscribe()
	defer unsubscribe()
	second, unsubscribeSecond := hub.Subscribe()
	unsubscribeSecond()

	hub.Broadcast(dashboard.Event{Name: "stats"})
	if e := <-first; e.Name != "stats" {
		t.Errorf("got event %q", e.Name)
	}
	if _, open := <-second; open {
		t.Error("an unsubscribed stream got an event")
	}

	hub.Disconnect()
	if _, open := <-first; open {
		t.Error("the stream is still open after Disconnect")
	}
	third, unsubscribeThird := hub.Subscribe()
	defer unsubscribeThird()
	hub.Close()
	if _, open := <-third; open {
		t.Error("the stream is still open after Close")
	}
	if late, _ := hub.Subscribe(); late != nil {
		if _, open := <-late; open {
			t.Error("a closed hub accepted a subscriber")
		}
	}
}

func TestHubDropsSlowSubscribers(t *testing.T) {
	hub := New()
	events, unsubscribe := hub.Subscribe()
	defer unsubscribe()
	for range bufferSize + 1 {
		hub.Broadcast(dashboard.Event{Name: "stats"})
	}
	received := 0
	for range events {
		received++
	}
	if received != bufferSize {
		t.Errorf("got %d events, want %d and then a closed stream", received, bufferSize)
	}
}
