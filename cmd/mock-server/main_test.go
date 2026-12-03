package main

import "testing"

func TestValidateLoopbackAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1:8090", "[::1]:8090", "localhost:8090"} {
		if err := validateLoopbackAddress(address); err != nil {
			t.Errorf("expected %q to be accepted: %v", address, err)
		}
	}
}

func TestRejectNonLoopbackMockAddresses(t *testing.T) {
	for _, address := range []string{":8090", "0.0.0.0:8090", "192.168.1.10:8090", "example.com:8090"} {
		if err := validateLoopbackAddress(address); err == nil {
			t.Errorf("expected %q to be rejected", address)
		}
	}
}
