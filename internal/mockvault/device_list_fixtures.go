package mockvault

// SeedDeviceListFixtures adds deterministic, read-only device-list identities
// for the isolated adapter mode. It is called only by the local mock-server
// executable; production integrations must provide their own disposable users.
func (s *Server) SeedDeviceListFixtures() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.devices["mock-device-list-a-active"] = map[string]any{
		"device_id":        "mock-device-list-a-active",
		"subject":          "device-list-a",
		"client_device_id": "device-list-a-active",
		"display_name":     "Device-list A active",
		"platform":         "ios",
		"created_at":       mockNow(),
		"revoked":          false,
	}
	s.devices["mock-device-list-a-revoked"] = map[string]any{
		"device_id":        "mock-device-list-a-revoked",
		"subject":          "device-list-a",
		"client_device_id": "device-list-a-revoked",
		"display_name":     "Device-list A revoked",
		"platform":         "web",
		"created_at":       mockNow(),
		"revoked":          true,
	}
	s.devices["mock-device-list-b-active"] = map[string]any{
		"device_id":        "mock-device-list-b-active",
		"subject":          "device-list-b",
		"client_device_id": "device-list-b-active",
		"display_name":     "Device-list B active",
		"platform":         "android",
		"created_at":       mockNow(),
		"revoked":          false,
	}
}
