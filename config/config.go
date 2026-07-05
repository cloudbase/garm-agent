package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/BurntSushi/toml"
	jwt "github.com/golang-jwt/jwt/v5"

	"github.com/cloudbase/garm/auth"
	"github.com/cloudbase/garm/params"
)

// NewConfig returns a new Config
func NewConfig(cfgFile string) (*Agent, error) {
	var config Agent
	if _, err := toml.DecodeFile(cfgFile, &config); err != nil {
		return nil, fmt.Errorf("error decoding toml: %w", err)
	}
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("error validating config: %w", err)
	}
	config.Proxy.populateEnv()
	return &config, nil
}

type Proxy struct {
	HTTPProxy  string `toml:"http_proxy" json:"http_proxy"`
	HTTPSProxy string `toml:"https_proxy" json:"https_proxy"`
	NoProxy    string `toml:"no_proxy" json:"no_proxy"`
}

func (p *Proxy) Validate() error {
	if p.HTTPProxy != "" {
		_, err := url.ParseRequestURI(p.HTTPProxy)
		if err != nil {
			return fmt.Errorf("invalid http_proxy: %w", err)
		}
	}

	if p.HTTPSProxy != "" {
		_, err := url.ParseRequestURI(p.HTTPSProxy)
		if err != nil {
			return fmt.Errorf("invalid https_proxy: %w", err)
		}
	}

	return nil
}

func (p *Proxy) populateEnv() {
	if p.HTTPProxy != "" {
		os.Setenv("http_proxy", p.HTTPProxy)
		os.Setenv("HTTP_PROXY", p.HTTPProxy)
	}

	if p.HTTPSProxy != "" {
		os.Setenv("https_proxy", p.HTTPSProxy)
		os.Setenv("HTTPS_PROXY", p.HTTPSProxy)
	}

	if p.NoProxy != "" {
		os.Setenv("no_proxy", p.NoProxy)
		os.Setenv("NO_PROXY", p.NoProxy)
	}
}

type Agent struct {
	// ServerURL is the agent endpoint on the GARM server that the agent needs to connect to.
	// Typically whis will be https://garm.example.com/agent.
	ServerURL string `toml:"server_url"`
	Token     string `toml:"token"`
	// ForceInsecure allows connecting to GARM over a plaintext ws:// / http://
	// URL. This sends the agent token in cleartext on every (re)connect and is
	// intended only for local development/testing. A plaintext transport
	// force-disables the remote shell (a shell must never be exposed over
	// cleartext); force_insecure with an https URL still allows the shell.
	ForceInsecure bool `toml:"force_insecure"`
	// WorkDir is the folder in which the runner will execute workflows.
	// In the case of github, it is expected that the WorkDir is also the installation
	// dir of the runner.
	WorkDir     string `toml:"work_dir"`
	LogFile     string `toml:"log_file"`
	Shell       string `toml:"shell"`
	EnableShell bool   `toml:"enable_shell"`
	// RunnerExecArgs is a list of command line parameters needed to launch the runner.
	// This must include the executable as the first arg and any needed subsequent parametes.
	// If the runner is started via a wrapper script, the fist argument must be the proper interpreter
	// that can launch the wrapper script. For example, if the runner is launched by a bash script, the
	// RunnerExecArgs will need to include: ["/bin/bash", "-C", "/path/to/script.sh", "any", "other", "args"].
	// If the runner is an ELF or a Windows executable, the first arg can be the runner itself.
	RunnerExecArgs []string `toml:"runner_cmdline"`
	// StateDBPath is the path on disk to the bbold DB file where the agent saves some state. Currently
	// the agent uses this file to store whether or not it has detected that a job was run. A runner may
	// pick up a job and run it while the connection between GARM and the agent was down. In which case,
	// the agent might not have notified GARM that it needs to be removed. We save state in this file for 2
	// reasond:
	//   * If a job runs and the agent gets restarted, it must not attempt to start the runner again
	//   * It needs to let GARM know that it can no longer be used and needs to be removed.
	//
	// The parent folder must allow tha agent process write access and expected to persist across reboots.
	StateDBPath string `toml:"state_db_path"`
	// MaxShellSessions is the maximum number of concurrent remote shell sessions.
	// Defaults to 5 if not set or zero.
	MaxShellSessions int `toml:"max_shell_sessions"`
	// Proxy allows setting proxy settings for the agent.
	Proxy Proxy `toml:"proxy" json:"proxy"`
}

func (a *Agent) Validate() error {
	if err := a.Proxy.Validate(); err != nil {
		return fmt.Errorf("failed to validate proxy settings: %w", err)
	}

	parsedURL, err := url.ParseRequestURI(a.ServerURL)
	if err != nil {
		return fmt.Errorf("invalid server_url: %w", err)
	}
	// The agent authenticates to GARM with a bearer JWT sent on the websocket
	// handshake, so by default the transport MUST be TLS. Accept only https/wss
	// and reject cleartext ws/http unless force_insecure is set. Canonicalize
	// wss->https: the websocket client only upgrades the dial to TLS when the
	// scheme is "https" (a bare "wss" would be dialed as cleartext ws), and the
	// shell gate keys off this scheme too.
	switch parsedURL.Scheme {
	case "https":
	case "wss":
		parsedURL.Scheme = "https"
		a.ServerURL = parsedURL.String()
	case "ws", "http":
		if !a.ForceInsecure {
			return fmt.Errorf("server_url must use https or wss to protect the agent token, got %q; set force_insecure to allow plaintext transport", parsedURL.Scheme)
		}
	default:
		return fmt.Errorf("unsupported server_url scheme %q (use https/wss, or ws/http with force_insecure)", parsedURL.Scheme)
	}

	// A shell must never be exposed over cleartext. Disable it when the
	// (effective) transport is not TLS — reachable only via force_insecure —
	// rather than failing the whole config. https/wss both resolve to https, so
	// force_insecure with an https URL still allows the shell.
	if parsedURL.Scheme != "https" {
		a.EnableShell = false
	}

	if a.Token == "" {
		return fmt.Errorf("missing token")
	}

	if _, err := a.TokenClaims(); err != nil {
		return fmt.Errorf("failed to parse token: %w", err)
	}

	if len(a.RunnerExecArgs) == 0 {
		return fmt.Errorf("runner_cmdline is not set")
	}

	if a.MaxShellSessions <= 0 {
		a.MaxShellSessions = 5
	}

	return nil
}

// TokenClaims decodes the JWT payload to read the agent's claims (IsAgent,
// ForgeType, etc.). The signature is intentionally not verified: the agent does
// not hold the server's signing key, and GARM validates the token
// authoritatively when the agent presents it over the websocket.
func (a *Agent) TokenClaims() (auth.InstanceJWTClaims, error) {
	claims := auth.InstanceJWTClaims{}
	_, err := jwt.ParseWithClaims(a.Token, &claims, nil)
	if err != nil && !errors.Is(err, jwt.ErrTokenUnverifiable) {
		return auth.InstanceJWTClaims{}, fmt.Errorf("failed to parse JWT token: %w", err)
	}

	if !claims.IsAgent {
		return auth.InstanceJWTClaims{}, fmt.Errorf("token is not agent scoped")
	}
	return claims, nil
}

func (a *Agent) ForgeType() (params.EndpointType, error) {
	claims, err := a.TokenClaims()
	if err != nil {
		return "", fmt.Errorf("failed to get token claims: %w", err)
	}
	forgeType := params.EndpointType(claims.ForgeType)
	switch forgeType {
	case params.GithubEndpointType, params.GiteaEndpointType:
	default:
		return "", fmt.Errorf("invalid forge type: %s", forgeType)
	}
	return forgeType, nil
}
