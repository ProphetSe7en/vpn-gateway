package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// GET /api/config must never return a stored password or API key, and
// saving the masked config back must keep the stored values: a mask
// written over the real credential would wipe it.
func TestGetConfigMasksCredentials(t *testing.T) {
	dir := t.TempDir()
	// Start from a copy of the shipped sample so the PUT below passes validation.
	sample, err := os.ReadFile("testdata/traffic.conf.sample")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "traffic.conf"), sample, 0o644); err != nil {
		t.Fatal(err)
	}
	const sabKey = "sabkey0123456789abcdef"
	const dispPass = "dispatcharr-secret-pass"
	ports := []PortMapping{
		{Port: 8080, Name: "sab", Type: "sabnzbd", APIKey: sabKey},
		{Port: 9191, Name: "disp", Type: "dispatcharr", Username: "admin", Password: dispPass},
	}
	data, _ := json.Marshal(map[string]any{"ports": ports})
	uiPath := filepath.Join(dir, ".traffic-ui.json")
	if err := os.WriteFile(uiPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	// traffic.conf newer than the UI file: the loader then takes the
	// settings from traffic.conf and the ports from the UI file, as on
	// an install that was configured by hand first.
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(filepath.Join(dir, "traffic.conf"), later, later); err != nil {
		t.Fatal(err)
	}
	saved := uiConfigPath
	uiConfigPath = uiPath
	t.Cleanup(func() { uiConfigPath = saved })
	app := &App{configPath: filepath.Join(dir, "traffic.conf")}

	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		app.handleGetConfig(w, httptest.NewRequest("GET", "/api/config", nil))
		body := w.Body.String()
		if w.Code != 200 {
			t.Fatalf("GET %d: code %d: %s", i+1, w.Code, body)
		}
		if strings.Contains(body, sabKey) || strings.Contains(body, dispPass) {
			t.Fatalf("GET %d returned a stored credential:\n%s", i+1, body)
		}
		if strings.Count(body, credentialMask) != 2 {
			t.Errorf("GET %d: want both credentials masked:\n%s", i+1, body)
		}
	}

	// The UI sends the masked config straight back on save. The mask must
	// be swapped for the stored value, not written over it.
	w := httptest.NewRecorder()
	app.handleGetConfig(w, httptest.NewRequest("GET", "/api/config", nil))
	put := httptest.NewRecorder()
	app.handlePutConfig(put, httptest.NewRequest("PUT", "/api/config", strings.NewReader(w.Body.String())))
	if put.Code != 200 {
		t.Fatalf("PUT of the masked config: code %d: %s", put.Code, put.Body.String())
	}
	cfg, err := loadConfig(app.configPath)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]PortMapping{}
	for _, p := range cfg.Ports {
		got[p.Port] = p
	}
	if got[8080].APIKey != sabKey {
		t.Errorf("SAB API key after round trip = %q, want the stored key", got[8080].APIKey)
	}
	if got[9191].Password != dispPass {
		t.Errorf("Dispatcharr password after round trip = %q, want the stored password", got[9191].Password)
	}
}
