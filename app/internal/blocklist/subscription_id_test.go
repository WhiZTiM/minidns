package blocklist

import "testing"

func TestNewSubscriptionID(t *testing.T) {
	// From: printf 'https://example.com/list.txt' | shasum -a 256
	const want = "2903a3aa42833ffa3377e505b3ba31e4"
	if got := NewSubscriptionID("https://example.com/list.txt").String(); got != want {
		t.Errorf("got %s, want %s: files compiled earlier would lose their subscriptions", got, want)
	}
}
