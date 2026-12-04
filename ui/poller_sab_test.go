package main

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

// When SABnzbd is not answering, the transport error used to carry the
// full request URL, API key included, into the "Test" response. The error
// must name the failure without the key.
func TestSABErrorDoesNotLeakAPIKey(t *testing.T) {
	// Find a loopback port with nothing listening on it.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()

	const key = "testkey0123456789abcdef"
	mapping := PortMapping{Port: port, APIKey: key}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = (&sabPoller{}).Verify(ctx, mapping)
	if err == nil {
		t.Fatal("Verify against a closed port returned no error")
	}
	if strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "apikey") {
		t.Fatalf("error text leaks the API key: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "sabnzbd: request failed") {
		t.Errorf("error text lost its context: %q", err.Error())
	}
}
