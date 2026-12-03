package stream

import (
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

var (
	// connectTimeout is how long New keeps trying the first connection,
	// for example while NATS still starts after a reboot.
	connectTimeout = 2 * time.Minute
	// connectWait is the pause between two tries of the first connection.
	connectWait = 2 * time.Second
)

var MODULE = fx.Module(
	"STREAM",
	fx.Provide(New),
)

type Config struct {
	Address string `yaml:"address"`
	Client  string `yaml:"client"`
	Token   string `yaml:"token"`
	Creds   string `yaml:"creds"`
}

func New(config Config, logger *zap.Logger) jetstream.JetStream {
	var err error
	var nc *nats.Conn
	var js jetstream.JetStream

	// After the first connection, the client reconnects without a limit.
	var opts = []nats.Option{
		nats.Name(config.Client),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(connectWait),
	}

	if config.Token != "" {
		opts = append(opts, nats.Token(config.Token))
	}

	if config.Creds != "" {
		opts = append(opts, nats.UserCredentials(config.Creds))
	}

	nc, err = connect(config.Address, opts, logger)
	if err != nil {
		logger.Fatal("failed to connect to nats", zap.Error(err))
	}

	js, err = jetstream.New(nc)
	if err != nil {
		logger.Fatal("failed to initialize jetstream", zap.Error(err))
	}

	return js
}

// connect tries to connect to NATS until it works or connectTimeout passes.
func connect(address string, opts []nats.Option, logger *zap.Logger) (*nats.Conn, error) {
	deadline := time.Now().Add(connectTimeout)
	for {
		nc, err := nats.Connect(address, opts...)
		if err == nil {
			return nc, nil
		}
		if time.Now().Add(connectWait).After(deadline) {
			return nil, err
		}
		logger.Warn("nats is not ready, trying again", zap.Error(err), zap.Duration("wait", connectWait))
		time.Sleep(connectWait)
	}
}
