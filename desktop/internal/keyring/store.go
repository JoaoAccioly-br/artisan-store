package keyring

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	gokeyring "github.com/zalando/go-keyring"
)

const (
	// DefaultServiceName identifica o aplicativo no keyring do SO.
	DefaultServiceName = "artisan-store-desktop"
	// DefaultAPIBaseURL define a URL padrão da API central em desenvolvimento local.
	DefaultAPIBaseURL = "http://localhost:8080"
	// DefaultPrinterPort define a porta TCP padrão para impressoras térmicas ESC/POS.
	DefaultPrinterPort = 9100
	// DefaultPaperWidth define a largura padrão da bobina em milímetros.
	DefaultPaperWidth = 80

	tokensAccountKey = "auth_tokens"
	settingsFileName = "settings.json"
)

// Tokens representa o par de tokens JWT mantido fora do WebView.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// IsEmpty informa se não há tokens de sessão armazenados.
func (t Tokens) IsEmpty() bool {
	return strings.TrimSpace(t.AccessToken) == "" && strings.TrimSpace(t.RefreshToken) == ""
}

// PrinterConfig armazena as preferências locais de impressão de comandas 80mm.
type PrinterConfig struct {
	Mode       string `json:"mode"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	PaperWidth int    `json:"paper_width"`
	StoreName  string `json:"store_name"`
}

// DefaultPrinterConfig retorna a configuração inicial padrão de impressão.
func DefaultPrinterConfig() PrinterConfig {
	return PrinterConfig{
		Mode:       "html",
		Host:       "",
		Port:       DefaultPrinterPort,
		PaperWidth: DefaultPaperWidth,
		StoreName:  "Artisan Store",
	}
}

// Normalize preenche valores padrão e higieniza campos da configuração de impressora.
func (c PrinterConfig) Normalize() PrinterConfig {
	out := c
	out.Mode = strings.ToLower(strings.TrimSpace(out.Mode))
	if out.Mode != "escpos" && out.Mode != "html" {
		out.Mode = "html"
	}
	out.Host = strings.TrimSpace(out.Host)
	if out.Port <= 0 || out.Port > 65535 {
		out.Port = DefaultPrinterPort
	}
	if out.PaperWidth <= 0 {
		out.PaperWidth = DefaultPaperWidth
	}
	out.StoreName = strings.TrimSpace(out.StoreName)
	return out
}

// Store abstrai o armazenamento seguro de credenciais e preferências locais do desktop.
type Store interface {
	GetTokens() (Tokens, error)
	SaveTokens(tokens Tokens) error
	ClearTokens() error
	GetAPIBaseURL() (string, error)
	SaveAPIBaseURL(baseURL string) error
	GetPrinterConfig() (PrinterConfig, error)
	SavePrinterConfig(cfg PrinterConfig) error
}

// Backend abstrai as chamadas ao keyring do SO para facilitar testes.
type Backend interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

type zalandoBackend struct{}

func (zalandoBackend) Get(service, user string) (string, error) {
	return gokeyring.Get(service, user)
}

func (zalandoBackend) Set(service, user, password string) error {
	return gokeyring.Set(service, user, password)
}

func (zalandoBackend) Delete(service, user string) error {
	return gokeyring.Delete(service, user)
}

type persistedSettings struct {
	APIBaseURL string        `json:"api_base_url"`
	Printer    PrinterConfig `json:"printer"`
}

// OSStore implementa Store usando o keyring do SO para tokens e arquivo local 0600 para preferências,
// com fallback em memória caso o daemon de keyring esteja indisponível (ex.: sessões headless).
type OSStore struct {
	mu          sync.RWMutex
	serviceName string
	configDir   string
	backend     Backend
	memTokens   Tokens
	hasMemToken bool
	memSettings *persistedSettings
}

// NewOSStore cria um Store durável usando o keyring padrão do SO.
func NewOSStore(serviceName string) *OSStore {
	svc := strings.TrimSpace(serviceName)
	if svc == "" {
		svc = DefaultServiceName
	}

	dir := ""
	if baseDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(baseDir) != "" {
		dir = filepath.Join(baseDir, svc)
	}

	return NewOSStoreWithBackend(svc, dir, zalandoBackend{})
}

// NewOSStoreWithBackend cria um OSStore com backend de keyring e diretório de configuração explícitos.
func NewOSStoreWithBackend(serviceName, configDir string, backend Backend) *OSStore {
	svc := strings.TrimSpace(serviceName)
	if svc == "" {
		svc = DefaultServiceName
	}
	if backend == nil {
		backend = zalandoBackend{}
	}
	return &OSStore{
		serviceName: svc,
		configDir:   strings.TrimSpace(configDir),
		backend:     backend,
	}
}

// GetTokens recupera os tokens armazenados no keyring do SO (ou fallback em memória).
func (s *OSStore) GetTokens() (Tokens, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	raw, err := s.backend.Get(s.serviceName, tokensAccountKey)
	if err != nil {
		if errors.Is(err, gokeyring.ErrNotFound) {
			if s.hasMemToken {
				return s.memTokens, nil
			}
			return Tokens{}, nil
		}
		if s.hasMemToken {
			return s.memTokens, nil
		}
		return Tokens{}, nil
	}

	var tokens Tokens
	if unmarshalErr := json.Unmarshal([]byte(raw), &tokens); unmarshalErr != nil {
		return Tokens{}, fmt.Errorf("decode keyring tokens: %w", unmarshalErr)
	}
	return tokens, nil
}

// SaveTokens persiste access e refresh tokens no keyring do SO (com fallback em memória em ambientes headless).
func (s *OSStore) SaveTokens(tokens Tokens) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	payload, err := json.Marshal(tokens)
	if err != nil {
		return fmt.Errorf("encode tokens: %w", err)
	}

	if setErr := s.backend.Set(s.serviceName, tokensAccountKey, string(payload)); setErr != nil {
		s.memTokens = tokens
		s.hasMemToken = true
		return nil
	}

	s.memTokens = Tokens{}
	s.hasMemToken = false
	return nil
}

// ClearTokens remove os tokens persistidos no keyring e no fallback em memória.
func (s *OSStore) ClearTokens() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.memTokens = Tokens{}
	s.hasMemToken = false

	err := s.backend.Delete(s.serviceName, tokensAccountKey)
	if err != nil && !errors.Is(err, gokeyring.ErrNotFound) {
		return nil
	}
	return nil
}

// GetAPIBaseURL retorna a URL base da API configurada ou a URL padrão local.
func (s *OSStore) GetAPIBaseURL() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	settings, err := s.readSettingsLocked()
	if err != nil {
		return DefaultAPIBaseURL, err
	}
	url := strings.TrimRight(strings.TrimSpace(settings.APIBaseURL), "/")
	if url == "" {
		return DefaultAPIBaseURL, nil
	}
	return url, nil
}

// SaveAPIBaseURL persiste a URL base da API nas configurações locais.
func (s *OSStore) SaveAPIBaseURL(baseURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleaned := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if cleaned == "" {
		return errors.New("api base url cannot be empty")
	}

	settings, err := s.readSettingsLocked()
	if err != nil {
		return err
	}
	settings.APIBaseURL = cleaned
	return s.writeSettingsLocked(settings)
}

// GetPrinterConfig retorna as configurações locais de impressora normalizadas.
func (s *OSStore) GetPrinterConfig() (PrinterConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	settings, err := s.readSettingsLocked()
	if err != nil {
		return DefaultPrinterConfig(), err
	}
	return settings.Printer.Normalize(), nil
}

// SavePrinterConfig valida, normaliza e persiste a configuração local de impressora.
func (s *OSStore) SavePrinterConfig(cfg PrinterConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings, err := s.readSettingsLocked()
	if err != nil {
		return err
	}
	settings.Printer = cfg.Normalize()
	return s.writeSettingsLocked(settings)
}

func (s *OSStore) readSettingsLocked() (persistedSettings, error) {
	defaults := persistedSettings{
		APIBaseURL: DefaultAPIBaseURL,
		Printer:    DefaultPrinterConfig(),
	}

	if s.configDir == "" {
		if s.memSettings != nil {
			return *s.memSettings, nil
		}
		return defaults, nil
	}

	path := filepath.Join(s.configDir, settingsFileName)
	data, err := os.ReadFile(path) //nolint:gosec // Caminho controlado internamente via UserConfigDir/configDir.
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if s.memSettings != nil {
				return *s.memSettings, nil
			}
			return defaults, nil
		}
		return defaults, fmt.Errorf("read desktop settings: %w", err)
	}

	var loaded persistedSettings
	if unmarshalErr := json.Unmarshal(data, &loaded); unmarshalErr != nil {
		return defaults, fmt.Errorf("decode desktop settings: %w", unmarshalErr)
	}
	if strings.TrimSpace(loaded.APIBaseURL) == "" {
		loaded.APIBaseURL = DefaultAPIBaseURL
	}
	loaded.Printer = loaded.Printer.Normalize()
	return loaded, nil
}

func (s *OSStore) writeSettingsLocked(settings persistedSettings) error {
	copySettings := settings
	s.memSettings = &copySettings

	if s.configDir == "" {
		return nil
	}

	if err := os.MkdirAll(s.configDir, 0o700); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encode desktop settings: %w", err)
	}

	path := filepath.Join(s.configDir, settingsFileName)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write desktop settings: %w", err)
	}
	return nil
}

// MemoryStore implementa Store inteiramente em memória para testes unitários isolados.
type MemoryStore struct {
	mu         sync.RWMutex
	tokens     Tokens
	apiBaseURL string
	printer    PrinterConfig
}

// NewMemoryStore cria uma instância limpa de MemoryStore com valores padrão.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		apiBaseURL: DefaultAPIBaseURL,
		printer:    DefaultPrinterConfig(),
	}
}

// GetTokens retorna os tokens atualmente armazenados em memória.
func (m *MemoryStore) GetTokens() (Tokens, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tokens, nil
}

// SaveTokens armazena os tokens em memória.
func (m *MemoryStore) SaveTokens(tokens Tokens) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens = tokens
	return nil
}

// ClearTokens limpa os tokens em memória.
func (m *MemoryStore) ClearTokens() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens = Tokens{}
	return nil
}

// GetAPIBaseURL retorna a URL base da API em memória.
func (m *MemoryStore) GetAPIBaseURL() (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.apiBaseURL, nil
}

// SaveAPIBaseURL atualiza a URL base da API em memória.
func (m *MemoryStore) SaveAPIBaseURL(baseURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cleaned := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if cleaned == "" {
		return errors.New("api base url cannot be empty")
	}
	m.apiBaseURL = cleaned
	return nil
}

// GetPrinterConfig retorna a configuração de impressora em memória.
func (m *MemoryStore) GetPrinterConfig() (PrinterConfig, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.printer.Normalize(), nil
}

// SavePrinterConfig atualiza a configuração de impressora em memória.
func (m *MemoryStore) SavePrinterConfig(cfg PrinterConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.printer = cfg.Normalize()
	return nil
}
