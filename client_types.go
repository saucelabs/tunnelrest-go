package rest

import (
	"cmp"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/saucelabs/tunnelrest-go/region"
)

// Memory contains client host memory info.
type Memory struct {
	// Total memory in bytes.
	Total uint64 `json:"total"`
	// Available memory in bytes.
	Available uint64 `json:"available"`
	// Used memory in bytes.
	Used uint64 `json:"used"`
	// Free memory in bytes.
	Free uint64 `json:"free"`
}

type Metadata struct {
	Build         string            `json:"build"`
	Command       string            `json:"command"`
	CommandArgs   string            `json:"command_args"`
	ExternalProxy string            `json:"external_proxy,omitempty"`
	Extra         map[string]string `json:"extra,omitempty"`
	GitVersion    string            `json:"git_version"`
	Hostname      string            `json:"hostname"`
	HostCPU       string            `json:"host_cpu,omitempty"`
	HostMemory    uint64            `json:"host_memory,omitempty"`
	NoFileLimit   uint64            `json:"nofile_limit"`
	Platform      string            `json:"platform"`
	Release       string            `json:"release"`
}

// CreateTunnelRequestV4 create Sauce Connect tunnel 4.X request.
type CreateTunnelRequestV4 struct {
	TunnelIdentifier *string `json:"tunnel_identifier"`
	Protocol         string  `json:"protocol,omitempty"`
	SharedTunnel     bool    `json:"shared_tunnel"`
	TunnelPool       bool    `json:"tunnel_pool"`
	NoProxyCaching   bool    `json:"no_proxy_caching"`
	KGPPort          int     `json:"ssh_port"`

	DomainNames      []string `json:"domain_names"`
	DirectDomains    []string `json:"direct_domains,omitempty"`
	FastFailRegexps  []string `json:"fast_fail_regexps,omitempty"`
	NoSSLBumpDomains []string `json:"no_ssl_bump_domains,omitempty"`

	ExtraInfo string   `json:"extra_info,omitempty"`
	Metadata  Metadata `json:"metadata"`
	VMVersion string   `json:"vm_version,omitempty"`
}

// CreateTunnelRequestV5 create Sauce Connect tunnel 5.X request.
type CreateTunnelRequestV5 struct {
	TunnelIdentifier string `json:"tunnel_identifier"`
	Protocol         string `json:"protocol"`
	Shared           string `json:"shared"`
	SharedTunnel     bool   `json:"shared_tunnel"`
	TunnelPool       bool   `json:"tunnel_pool"`

	TunnelDomains         []string `json:"tunnel_domains,omitempty"`
	DirectDomains         []string `json:"direct_domains,omitempty"`
	DenyDomains           []string `json:"deny_domains,omitempty"`
	TLSResignDomains      []string `json:"tls_resign_domains,omitempty"`
	TLSPassthroughDomains []string `json:"tls_passthrough_domains,omitempty"`

	Metadata Metadata `json:"metadata,omitempty"`
}

type ClientStatusRequest struct {
	KGPConnected         bool    `json:"kgp_is_connected"`
	StatusChangeDuration int64   `json:"kgp_seconds_since_last_status_change"`
	Memory               *Memory `json:"memory,omitempty"`
}

// TunnelState contains a detailed tunnel information as returned by REST API.
type TunnelState struct {
	CreationTime     int      `json:"creation_time"`
	ShutdownTime     int      `json:"shutdown_time,omitempty"`
	ExtraInfo        string   `json:"extra_info,omitempty"`
	Host             string   `json:"host"`
	ID               string   `json:"id"`
	IP               string   `json:"ip_address,omitempty"`
	Metadata         Metadata `json:"metadata,omitempty"`
	Owner            string   `json:"owner"`
	Shared           string   `json:"shared,omitempty"`
	SharedTunnel     bool     `json:"shared_tunnel"`
	IsReady          bool     `json:"is_ready"`
	ShutdownReason   string   `json:"shutdown_reason,omitempty"`
	Status           string   `json:"status"`
	TunnelIdentifier string   `json:"tunnel_identifier"`
	UserShutdown     *bool    `json:"user_shutdown,omitempty"`
}

type TunnelStateWithMessages struct {
	TunnelState
	Messages SCMessages `json:"messages,omitempty"`
}

// UpdateClientStatusResponse is the REST API response.
type UpdateClientStatusResponse struct {
	ID     string `json:"id"`
	Result bool   `json:"result"`
}

// ClientConfiguration definition.
type ClientConfiguration struct {
	Experimental         []string        `json:"experimental,omitempty"`
	JobWaitTimeout       int             `json:"job_wait_timeout,omitempty"`
	KGPHandshakeTimeout  int             `json:"kgp_handshake_timeout,omitempty"`
	MaxMissedAcks        int             `json:"max_missed_acks,omitempty"`
	ClientStatusInterval int             `json:"client_status_interval,omitempty"`
	ClientStatusTimeout  int             `json:"client_status_timeout,omitempty"`
	Regions              []region.Region `json:"regions,omitempty"`
	ScproxyWriteLimit    int             `json:"scproxy_write_limit,omitempty"`
	ScproxyReadLimit     int             `json:"scproxy_read_limit,omitempty"`
	ServerStatusInterval int             `json:"server_status_interval,omitempty"`
	ServerStatusTimeout  int             `json:"server_status_timeout,omitempty"`
	OAuth2CheckInterval  int             `json:"oauth2_check_interval,omitempty"`
	StartTimeout         int             `json:"start_timeout,omitempty"`
}

// SCMessages contains messages that grouped by the severity level.
type SCMessages struct {
	Fatal   []string `json:"fatal,omitempty"`
	Info    []string `json:"info,omitempty"`
	Warning []string `json:"warning,omitempty"`
}

// SCUpdates contains a response from /updates endpoint.
type SCUpdates struct {
	SCMessages
	Configuration ClientConfiguration `json:"configuration"`
}

// ClientDownloadInfo contains a SC client download info.
type ClientDownloadInfo struct {
	DownloadURL string `json:"download_url"`
	SHA1        string `json:"sha1"`
}

// DownloadByPlatform contains a SC client download info per platform.
type DownloadByPlatform struct {
	Linux      ClientDownloadInfo `json:"linux"`
	LinuxARM64 ClientDownloadInfo `json:"linux-arm64,omitempty"`
	Win32      ClientDownloadInfo `json:"win32,omitempty"`
	MacOS      ClientDownloadInfo `json:"osx"`
}

// SCVersions contains a response from /versions endpoint.
type SCVersions struct {
	Latest        string                        `json:"latest_version"`
	ClientVersion string                        `json:"client_version,omitempty"`
	Status        string                        `json:"status,omitempty"`
	InfoURL       string                        `json:"info_url"`
	DownloadURL   string                        `json:"download_url"`
	SHA1          string                        `json:"sha1"`
	Warning       []string                      `json:"warning,omitempty"`
	Downloads     DownloadByPlatform            `json:"downloads"`
	AllDownloads  map[string]DownloadByPlatform `json:"all_downloads,omitempty"`
}

type OAuth2Token struct {
	AccessToken string
	// OAuth2 token endpoint gives us number of seconds after which token expires - we convert
	// that to a timestamp after which token should be refreshed. Token fetching logic will assume
	// a resonable time window (like 80% of token expiration) to allow scheduled refreshes
	RefreshAfter time.Time
}

type OAuth2TokenIssueRequest struct {
	GrantType    string `json:"grant_type"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Audience     string `json:"audience"`
}

// convert to url.Values type map, because OAuth2 endpoints need urlencoded form and not json :(
func (r OAuth2TokenIssueRequest) ToURLValues() url.Values {
	values := url.Values{}

	t := reflect.TypeOf(r)
	v := reflect.ValueOf(r)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldTag := strings.Split(field.Tag.Get("json"), ",")[0]
		values.Add(cmp.Or(fieldTag, field.Name), v.Field(i).String())
	}

	return values
}

type OAuth2TokenIssueResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    uint   `json:"expires_in"`
}

func (m Memory) String() string {
	return fmt.Sprintf("Total: %d, Available: %d, Used: %d, Free: %d",
		m.Total, m.Available, m.Used, m.Free)
}
