//go:build natsreceipt

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"time"

	"github.com/divibisoul/Orquestrador-/backend"
	"github.com/nats-io/nats.go"
)

const vagusReceiptSubject = "soul.n07.vagus.receipt"
const vagusReceiptStream = "SOUL_VAGUS_RECEIPTS"

func configureVagusReceiptTransport(p *backend.SARAProxy) (func(), error) {
	address := os.Getenv("N07_VAGUS_NATS_URL")
	noop := func() {}
	if address == "" {
		return noop, nil
	}
	if !p.Configured() {
		return noop, errors.New("NATS receipt transport requires canonical SARA")
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "nats" || u.User != nil || u.RawQuery != "" || u.Path != "" || u.Fragment != "" || u.Port() == "" {
		return noop, errors.New("NATS receipt transport requires explicit loopback nats URL")
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() {
		return noop, errors.New("NATS receipt transport currently restricted to loopback")
	}
	username, password := os.Getenv("N07_VAGUS_NATS_USER"), os.Getenv("N07_VAGUS_NATS_PASSWORD")
	if username == "" || password == "" {
		return noop, errors.New("NATS receipt transport requires authentication")
	}
	nc, err := nats.Connect(address, nats.UserInfo(username, password), nats.Timeout(2*time.Second), nats.NoReconnect(), nats.NoEcho())
	if err != nil {
		return noop, errors.New("NATS receipt connection unavailable")
	}
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return noop, errors.New("NATS JetStream unavailable")
	}
	// Existing scoped stream only; never create or alter broker state on bootstrap.
	// Receipt metadata carries no Vagus payload, user content, or authorization token.
	p.VagusReceiptObserver = func(ctx context.Context, r backend.VagusReceipt) error {
		body, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if len(body) > 8192 {
			return errors.New("Vagus receipt exceeds metadata limit")
		}
		digest := sha256.Sum256(body)
		ack, err := js.Publish(vagusReceiptSubject, body, nats.Context(ctx), nats.ExpectStream(vagusReceiptStream), nats.MsgId(hex.EncodeToString(digest[:])))
		if err != nil {
			return err
		}
		if ack == nil || ack.Stream != vagusReceiptStream || ack.Sequence == 0 {
			return errors.New("receipt ack invalid")
		}
		return nil
	}
	return nc.Close, nil
}
