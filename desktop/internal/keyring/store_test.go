package keyring

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	gokeyring "github.com/zalando/go-keyring"
)

type fakeKeyringBackend struct {
	mu     sync.Mutex
	data   map[string]string
	getErr error
	setErr error
	delErr error
	setCnt int
	delCnt int
	getCnt int
}

func newFakeKeyringBackend() *fakeKeyringBackend {
	return &fakeKeyringBackend{
		data: make(map[string]string),
	}
}

func (f *fakeKeyringBackend) key(service, user string) string {
	return service + "::" + user
}

func (f *fakeKeyringBackend) Get(service, user string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.getCnt++
	if f.getErr != nil {
		return "", f.getErr
	}
	v, ok := f.data[f.key(service, user)]
	if !ok {
		return "", gokeyring.ErrNotFound
	}
	return v, nil
}

func (f *fakeKeyringBackend) Set(service, user, password string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setCnt++
	if f.setErr != nil {
		return f.setErr
	}
	f.data[f.key(service, user)] = password
	return nil
}

func (f *fakeKeyringBackend) Delete(service, user string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCnt++
	if f.delErr != nil {
		return f.delErr
	}
	k := f.key(service, user)
	if _, ok := f.data[k]; !ok {
		return gokeyring.ErrNotFound
	}
	delete(f.data, k)
	return nil
}

func TestMemoryStore_RoundTrips(t *testing.T) {
	store := NewMemoryStore()

	tokens, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() unexpected error: %v", err)
	}
	if !tokens.IsEmpty() {
		t.Fatalf("expected empty initial tokens, got %+v", tokens)
	}

	wantTokens := Tokens{AccessToken: "acc-123", RefreshToken: "ref-456"}
	if saveErr := store.SaveTokens(wantTokens); saveErr != nil {
		t.Fatalf("SaveTokens() unexpected error: %v", saveErr)
	}
	gotTokens, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() after save unexpected error: %v", err)
	}
	if gotTokens != wantTokens {
		t.Fatalf("got tokens %+v, want %+v", gotTokens, wantTokens)
	}

	if clearErr := store.ClearTokens(); clearErr != nil {
		t.Fatalf("ClearTokens() unexpected error: %v", clearErr)
	}
	gotTokens, err = store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() after clear unexpected error: %v", err)
	}
	if !gotTokens.IsEmpty() {
		t.Fatalf("expected empty tokens after clear, got %+v", gotTokens)
	}

	baseURL, err := store.GetAPIBaseURL()
	if err != nil {
		t.Fatalf("GetAPIBaseURL() unexpected error: %v", err)
	}
	if baseURL != DefaultAPIBaseURL {
		t.Fatalf("got default baseURL %q, want %q", baseURL, DefaultAPIBaseURL)
	}

	if saveErr := store.SaveAPIBaseURL("  https://api.doceria.com///  "); saveErr != nil {
		t.Fatalf("SaveAPIBaseURL() unexpected error: %v", saveErr)
	}
	baseURL, err = store.GetAPIBaseURL()
	if err != nil {
		t.Fatalf("GetAPIBaseURL() after save unexpected error: %v", err)
	}
	if baseURL != "https://api.doceria.com" {
		t.Fatalf("got trimmed baseURL %q, want %q", baseURL, "https://api.doceria.com")
	}

	if emptyErr := store.SaveAPIBaseURL("   "); emptyErr == nil {
		t.Fatal("expected error saving empty API base URL, got nil")
	}

	if printerErr := store.SavePrinterConfig(PrinterConfig{
		Mode:       "  ESCPOS ",
		Host:       " 192.168.1.50 ",
		Port:       9100,
		PaperWidth: 80,
		StoreName:  " Doceria Real ",
	}); printerErr != nil {
		t.Fatalf("SavePrinterConfig() unexpected error: %v", printerErr)
	}
	cfg, err := store.GetPrinterConfig()
	if err != nil {
		t.Fatalf("GetPrinterConfig() unexpected error: %v", err)
	}
	if cfg.Mode != "escpos" || cfg.Host != "192.168.1.50" || cfg.Port != 9100 || cfg.PaperWidth != 80 || cfg.StoreName != "Doceria Real" {
		t.Fatalf("unexpected normalized printer config: %+v", cfg)
	}
}

func TestOSStore_KeyringAndSettingsRoundTrip(t *testing.T) {
	cfgDir := t.TempDir()
	backend := newFakeKeyringBackend()
	store := NewOSStoreWithBackend("artisan-test", cfgDir, backend)

	if err := store.SaveTokens(Tokens{AccessToken: "jwt-a", RefreshToken: "rt-b"}); err != nil {
		t.Fatalf("SaveTokens() error: %v", err)
	}

	// New store instance sharing the same backend + config dir must read persisted data.
	store2 := NewOSStoreWithBackend("artisan-test", cfgDir, backend)
	tokens, err := store2.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() from store2 error: %v", err)
	}
	if tokens.AccessToken != "jwt-a" || tokens.RefreshToken != "rt-b" {
		t.Fatalf("unexpected tokens from store2: %+v", tokens)
	}

	if saveErr := store.SaveAPIBaseURL("http://10.0.0.5:8080/"); saveErr != nil {
		t.Fatalf("SaveAPIBaseURL() error: %v", saveErr)
	}
	if saveErr := store.SavePrinterConfig(PrinterConfig{
		Mode:       "escpos",
		Host:       "192.168.0.25",
		Port:       9100,
		PaperWidth: 80,
		StoreName:  "Doceria Central",
	}); saveErr != nil {
		t.Fatalf("SavePrinterConfig() error: %v", saveErr)
	}

	// Reload from disk.
	gotURL, err := store2.GetAPIBaseURL()
	if err != nil {
		t.Fatalf("GetAPIBaseURL() error: %v", err)
	}
	if gotURL != "http://10.0.0.5:8080" {
		t.Fatalf("got baseURL %q, want %q", gotURL, "http://10.0.0.5:8080")
	}

	gotCfg, err := store2.GetPrinterConfig()
	if err != nil {
		t.Fatalf("GetPrinterConfig() error: %v", err)
	}
	if gotCfg.Mode != "escpos" || gotCfg.Host != "192.168.0.25" || gotCfg.StoreName != "Doceria Central" {
		t.Fatalf("got printer config %+v", gotCfg)
	}

	info, statErr := os.Stat(filepath.Join(cfgDir, settingsFileName))
	if statErr != nil {
		t.Fatalf("settings file stat error: %v", statErr)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected settings file mode 0600, got %o", info.Mode().Perm())
	}

	if clearErr := store.ClearTokens(); clearErr != nil {
		t.Fatalf("ClearTokens() error: %v", clearErr)
	}
	tokensAfterClear, err := store2.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() after clear error: %v", err)
	}
	if !tokensAfterClear.IsEmpty() {
		t.Fatalf("expected empty tokens after clear, got %+v", tokensAfterClear)
	}
}

func TestOSStore_HeadlessKeyringFallback(t *testing.T) {
	backend := newFakeKeyringBackend()
	backend.setErr = errors.New("dbus secret service unavailable")
	backend.getErr = errors.New("dbus secret service unavailable")
	backend.delErr = errors.New("dbus secret service unavailable")

	store := NewOSStoreWithBackend("artisan-headless", "", backend)

	want := Tokens{AccessToken: "mem-acc", RefreshToken: "mem-ref"}
	if err := store.SaveTokens(want); err != nil {
		t.Fatalf("SaveTokens() should fall back to memory without error, got: %v", err)
	}
	got, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() fallback error: %v", err)
	}
	if got != want {
		t.Fatalf("got fallback tokens %+v, want %+v", got, want)
	}

	if clearErr := store.ClearTokens(); clearErr != nil {
		t.Fatalf("ClearTokens() fallback error: %v", clearErr)
	}
	got, err = store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() after clear fallback error: %v", err)
	}
	if !got.IsEmpty() {
		t.Fatalf("expected empty tokens after clear in fallback mode, got %+v", got)
	}
}

func TestPrinterConfig_NormalizeDefaultsAndBounds(t *testing.T) {
	norm := (PrinterConfig{
		Mode:       "invalid",
		Host:       "  localhost ",
		Port:       70000,
		PaperWidth: -10,
		StoreName:  "  ",
	}).Normalize()

	if norm.Mode != "html" {
		t.Fatalf("got mode %q, want html", norm.Mode)
	}
	if norm.Host != "localhost" {
		t.Fatalf("got host %q, want localhost", norm.Host)
	}
	if norm.Port != DefaultPrinterPort {
		t.Fatalf("got port %d, want %d", norm.Port, DefaultPrinterPort)
	}
	if norm.PaperWidth != DefaultPaperWidth {
		t.Fatalf("got paper width %d, want %d", norm.PaperWidth, DefaultPaperWidth)
	}
}
