package main

import (
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
)

func TestNewOmiseGateways(t *testing.T) {
	g := newOmiseGateways(&config.Config{PaymentGateway: config.PaymentGatewayOmise, OmiseAPIBase: "http://x", OmiseSecretKey: "skey_test_x"})
	if g.charges == nil || g.refunds == nil {
		t.Fatal("omise must build both gateways")
	}
	// A key under the simulator still builds them: the Omise poller and
	// refund worker finish Omise work started before a switch.
	g = newOmiseGateways(&config.Config{PaymentGateway: config.PaymentGatewaySimulator, OmiseAPIBase: "http://x", OmiseSecretKey: "skey_test_x"})
	if g.charges == nil || g.refunds == nil {
		t.Fatal("a key under the simulator must build both gateways")
	}
	g = newOmiseGateways(&config.Config{PaymentGateway: config.PaymentGatewaySimulator})
	if g.charges != nil || g.refunds != nil {
		t.Fatal("no key must leave gateways nil")
	}
}
