package stream

import (
	"net"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestConnectTriesAgainUntilTheTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := "nats://" + listener.Addr().String()
	_ = listener.Close()

	connectTimeout, connectWait = 300*time.Millisecond, 50*time.Millisecond
	core, logs := observer.New(zap.WarnLevel)
	start := time.Now()
	_, err = connect(address, []nats.Option{nats.Timeout(50 * time.Millisecond)}, zap.New(core))
	if err == nil {
		t.Fatal("connect to a closed port worked")
	}
	if elapsed := time.Since(start); elapsed < 200*time.Millisecond {
		t.Fatalf("connect gave up after %s, want about %s", elapsed, connectTimeout)
	}
	if logs.Len() < 2 {
		t.Fatalf("connect logged %d tries, want at least 2", logs.Len())
	}
}
