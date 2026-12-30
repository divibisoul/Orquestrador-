//go:build !natsreceipt

package main

import (
	"errors"
	"github.com/divibisoul/Orquestrador-/backend"
	"os"
)

func configureVagusReceiptTransport(_ *backend.SARAProxy) (func(), error) {
	if os.Getenv("N07_VAGUS_NATS_URL") != "" {
		return func() {}, errors.New("NATS receipt option requires the natsreceipt build")
	}
	return func() {}, nil
}
