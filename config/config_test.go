package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewConfig(t *testing.T) {
	tests := []struct {
		name        string
		configData  string
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			configData: `server_url = "https://garm.example.com/agent"
token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
work_dir = "/opt/runner"
log_file = "/var/log/garm-agent.log"
shell = "/bin/bash"
enable_shell = true
runner_cmdline = ["/opt/runner/run.sh"]
state_db_path = "/var/lib/garm-agent/state.db"
`,
			expectError: false,
		},
		{
			name: "missing server_url",
			configData: `token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
work_dir = "/opt/runner"
runner_cmdline = ["/opt/runner/run.sh"]
`,
			expectError: true,
			errorMsg:    "invalid server_url",
		},
		{
			name: "invalid server_url",
			configData: `server_url = "not-a-valid-url"
token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
work_dir = "/opt/runner"
runner_cmdline = ["/opt/runner/run.sh"]
`,
			expectError: true,
			errorMsg:    "invalid server_url",
		},
		{
			name: "missing token",
			configData: `server_url = "https://garm.example.com/agent"
work_dir = "/opt/runner"
runner_cmdline = ["/opt/runner/run.sh"]
`,
			expectError: true,
			errorMsg:    "missing token",
		},
		{
			name: "missing runner_cmdline",
			configData: `server_url = "https://garm.example.com/agent"
token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
work_dir = "/opt/runner"
`,
			expectError: true,
			errorMsg:    "runner_cmdline is not set",
		},
		{
			name: "invalid toml syntax",
			configData: `server_url = "https://garm.example.com/agent"
token = [invalid
`,
			expectError: true,
			errorMsg:    "error decoding toml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			configFile := filepath.Join(tmpDir, "config.toml")

			if err := os.WriteFile(configFile, []byte(tt.configData), 0o600); err != nil {
				t.Fatalf("failed to write test config file: %v", err)
			}

			cfg, err := NewConfig(configFile)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errorMsg)
				} else if tt.errorMsg != "" && !contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if cfg == nil {
					t.Error("expected non-nil config")
				}
			}
		})
	}
}

func TestAgentValidate(t *testing.T) {
	tests := []struct {
		name        string
		config      Agent
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: Agent{
				ServerURL:      "https://garm.example.com/agent",
				Token:          "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature",
				WorkDir:        "/opt/runner",
				RunnerExecArgs: []string{"/opt/runner/run.sh"},
			},
			expectError: false,
		},
		{
			name: "invalid url",
			config: Agent{
				ServerURL:      "not a url",
				Token:          "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature",
				RunnerExecArgs: []string{"/opt/runner/run.sh"},
			},
			expectError: true,
			errorMsg:    "invalid server_url",
		},
		{
			name: "empty token",
			config: Agent{
				ServerURL:      "https://garm.example.com/agent",
				Token:          "",
				RunnerExecArgs: []string{"/opt/runner/run.sh"},
			},
			expectError: true,
			errorMsg:    "missing token",
		},
		{
			name: "empty runner exec args",
			config: Agent{
				ServerURL: "https://garm.example.com/agent",
				Token:     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature",
			},
			expectError: true,
			errorMsg:    "runner_cmdline is not set",
		},
		{
			name: "non-agent token",
			config: Agent{
				ServerURL:      "https://garm.example.com/agent",
				Token:          "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6ZmFsc2UsImZvcmdlX3R5cGUiOiJnaXRodWIifQ.dummysignature",
				RunnerExecArgs: []string{"/opt/runner/run.sh"},
			},
			expectError: true,
			errorMsg:    "token is not agent scoped",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errorMsg)
				} else if !contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestAgentTokenClaims(t *testing.T) {
	tests := []struct {
		name        string
		token       string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid agent token",
			token:       "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature",
			expectError: false,
		},
		{
			name:        "non-agent token",
			token:       "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6ZmFsc2UsImZvcmdlX3R5cGUiOiJnaXRodWIifQ.dummysignature",
			expectError: true,
			errorMsg:    "token is not agent scoped",
		},
		{
			name:        "invalid token format",
			token:       "invalid.token",
			expectError: true,
			errorMsg:    "failed to parse JWT token",
		},
		{
			name:        "empty token",
			token:       "",
			expectError: true,
			errorMsg:    "failed to parse JWT token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := Agent{Token: tt.token}
			claims, err := agent.TokenClaims()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errorMsg)
				} else if !contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if !claims.IsAgent {
					t.Error("expected IsAgent to be true")
				}
			}
		})
	}
}

func TestAgentForgeType(t *testing.T) {
	tests := []struct {
		name        string
		token       string
		expectType  string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "github forge type",
			token:       "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature",
			expectType:  "github",
			expectError: false,
		},
		{
			name:        "gitea forge type",
			token:       "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGVhIn0.dummysignature",
			expectType:  "gitea",
			expectError: false,
		},
		{
			name:        "invalid forge type",
			token:       "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImludmFsaWQifQ.dummysignature",
			expectError: true,
			errorMsg:    "invalid forge type",
		},
		{
			name:        "non-agent token",
			token:       "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6ZmFsc2UsImZvcmdlX3R5cGUiOiJnaXRodWIifQ.dummysignature",
			expectError: true,
			errorMsg:    "token is not agent scoped",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := Agent{Token: tt.token}
			forgeType, err := agent.ForgeType()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errorMsg)
				} else if !contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if string(forgeType) != tt.expectType {
					t.Errorf("expected forge type %q, got %q", tt.expectType, forgeType)
				}
			}
		})
	}
}

func TestNewConfigFileNotFound(t *testing.T) {
	_, err := NewConfig("/nonexistent/config.toml")
	if err == nil {
		t.Error("expected error for non-existent config file")
	}
	if !contains(err.Error(), "error decoding toml") {
		t.Errorf("expected error about toml decoding, got: %v", err)
	}
}

func TestServerURLTLSEnforcement(t *testing.T) {
	const agentToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
	tests := []struct {
		name           string
		serverURL      string
		forceInsecure  bool
		enableShell    bool
		wantErr        string // substring to match; "" means expect no error
		wantURL        string // expected normalized ServerURL when no error
		shellForcedOff bool   // when true, EnableShell must be false after Validate
	}{
		{name: "https accepted unchanged", serverURL: "https://garm.example.com/agent", wantURL: "https://garm.example.com/agent"},
		{name: "wss normalized to https", serverURL: "wss://garm.example.com/agent", wantURL: "https://garm.example.com/agent"},
		{name: "ws rejected without force_insecure", serverURL: "ws://garm.example.com/agent", wantErr: "https or wss"},
		{name: "http rejected without force_insecure", serverURL: "http://garm.example.com/agent", wantErr: "https or wss"},
		{name: "ws allowed with force_insecure", serverURL: "ws://garm.example.com/agent", forceInsecure: true, wantURL: "ws://garm.example.com/agent"},
		{name: "http allowed with force_insecure", serverURL: "http://garm.example.com/agent", forceInsecure: true, wantURL: "http://garm.example.com/agent"},
		{name: "force_insecure over plaintext disables enable_shell", serverURL: "ws://garm.example.com/agent", forceInsecure: true, enableShell: true, wantURL: "ws://garm.example.com/agent", shellForcedOff: true},
		{name: "force_insecure over https keeps enable_shell", serverURL: "https://garm.example.com/agent", forceInsecure: true, enableShell: true, wantURL: "https://garm.example.com/agent"},
		{name: "unsupported scheme rejected", serverURL: "ftp://garm.example.com/agent", wantErr: "unsupported server_url scheme"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Agent{
				ServerURL:      tt.serverURL,
				Token:          agentToken,
				RunnerExecArgs: []string{"/opt/runner/run.sh"},
				ForceInsecure:  tt.forceInsecure,
				EnableShell:    tt.enableShell,
			}
			err := cfg.Validate()
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected Validate to reject %q, got nil", tt.serverURL)
				}
				if !contains(err.Error(), tt.wantErr) {
					t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.serverURL, err)
			}
			if cfg.ServerURL != tt.wantURL {
				t.Errorf("expected normalized ServerURL %q, got %q", tt.wantURL, cfg.ServerURL)
			}
			if tt.shellForcedOff && cfg.EnableShell {
				t.Errorf("expected EnableShell to be forced off over plaintext")
			}
			if !tt.shellForcedOff && tt.enableShell && !cfg.EnableShell {
				t.Errorf("expected EnableShell to remain enabled over TLS")
			}
		})
	}
}

func TestProxyValidate(t *testing.T) {
	tests := []struct {
		name    string
		proxy   Proxy
		wantErr string // substring to match; empty means expect no error
	}{
		{name: "empty proxy is valid", proxy: Proxy{}},
		{name: "valid http_proxy", proxy: Proxy{HTTPProxy: "http://proxy.example.com:8080"}},
		{name: "valid https_proxy", proxy: Proxy{HTTPSProxy: "http://proxy.example.com:8443"}},
		{name: "both valid", proxy: Proxy{HTTPProxy: "http://proxy:8080", HTTPSProxy: "http://proxy:8443"}},
		{name: "no_proxy is not validated", proxy: Proxy{NoProxy: "localhost,127.0.0.1,not a url"}},
		{name: "invalid http_proxy", proxy: Proxy{HTTPProxy: "not a url"}, wantErr: "invalid http_proxy"},
		{name: "invalid https_proxy", proxy: Proxy{HTTPSProxy: "not a url"}, wantErr: "invalid https_proxy"},
		{name: "https checked even when http valid", proxy: Proxy{HTTPProxy: "http://ok:8080", HTTPSProxy: "not a url"}, wantErr: "invalid https_proxy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.proxy.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

// proxyEnvKeys are the environment variables populateEnv writes. Tests use
// t.Setenv on each so the process environment is restored afterwards, even
// though populateEnv itself calls os.Setenv directly.
var proxyEnvKeys = []string{"http_proxy", "HTTP_PROXY", "https_proxy", "HTTPS_PROXY", "no_proxy", "NO_PROXY"}

func TestProxyPopulateEnv(t *testing.T) {
	for _, k := range proxyEnvKeys {
		t.Setenv(k, "")
	}

	p := Proxy{
		HTTPProxy:  "http://proxy.example.com:8080",
		HTTPSProxy: "http://secure.example.com:8443",
		NoProxy:    "localhost,127.0.0.1,.internal",
	}
	p.populateEnv()

	want := map[string]string{
		"http_proxy":  p.HTTPProxy,
		"HTTP_PROXY":  p.HTTPProxy,
		"https_proxy": p.HTTPSProxy,
		"HTTPS_PROXY": p.HTTPSProxy,
		"no_proxy":    p.NoProxy,
		"NO_PROXY":    p.NoProxy,
	}
	for k, v := range want {
		if got := os.Getenv(k); got != v {
			t.Errorf("env %s = %q, want %q", k, got, v)
		}
	}
}

func TestProxyPopulateEnvSkipsEmptyFields(t *testing.T) {
	// An empty field must not clobber a proxy value already present in the
	// environment (populateEnv only writes non-empty fields).
	for _, k := range proxyEnvKeys {
		t.Setenv(k, "preexisting")
	}
	(&Proxy{}).populateEnv()
	for _, k := range proxyEnvKeys {
		if got := os.Getenv(k); got != "preexisting" {
			t.Errorf("empty Proxy overwrote %s: got %q, want %q", k, got, "preexisting")
		}
	}
}

func TestNewConfigPopulatesProxyEnv(t *testing.T) {
	for _, k := range proxyEnvKeys {
		t.Setenv(k, "")
	}
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.toml")
	data := `server_url = "https://garm.example.com/agent"
token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
runner_cmdline = ["/opt/runner/run.sh"]

[proxy]
http_proxy = "http://proxy.example.com:8080"
https_proxy = "http://proxy.example.com:8080"
no_proxy = "localhost,.internal"
`
	if err := os.WriteFile(configFile, []byte(data), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	cfg, err := NewConfig(configFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// toml tags decode into the Proxy struct
	if cfg.Proxy.HTTPProxy != "http://proxy.example.com:8080" {
		t.Errorf("HTTPProxy = %q, want %q", cfg.Proxy.HTTPProxy, "http://proxy.example.com:8080")
	}
	if cfg.Proxy.NoProxy != "localhost,.internal" {
		t.Errorf("NoProxy = %q, want %q", cfg.Proxy.NoProxy, "localhost,.internal")
	}
	// NewConfig populated the process environment
	if got := os.Getenv("HTTP_PROXY"); got != "http://proxy.example.com:8080" {
		t.Errorf("HTTP_PROXY = %q, want it populated by NewConfig", got)
	}
	if got := os.Getenv("NO_PROXY"); got != "localhost,.internal" {
		t.Errorf("NO_PROXY = %q, want %q", got, "localhost,.internal")
	}
}

func TestNewConfigRejectsInvalidProxy(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.toml")
	data := `server_url = "https://garm.example.com/agent"
token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc19hZ2VudCI6dHJ1ZSwiZm9yZ2VfdHlwZSI6ImdpdGh1YiJ9.dummysignature"
runner_cmdline = ["/opt/runner/run.sh"]

[proxy]
http_proxy = "not a url"
`
	if err := os.WriteFile(configFile, []byte(data), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	if _, err := NewConfig(configFile); err == nil || !contains(err.Error(), "invalid http_proxy") {
		t.Errorf("expected invalid http_proxy error, got %v", err)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
