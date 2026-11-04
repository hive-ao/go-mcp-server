// Package tools registers client-mcp's tools.
//
// client-cli's --show-secrets flag is deliberately not exposed: agent output
// lands in conversation logs, so secret header values stay redacted.
package tools

import (
	"strconv"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const closedNote = " — closed by default: runs only if a person allowed it in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user)"

// HTTPRequestInput is the input for the http_request tool.
type HTTPRequestInput struct {
	Method       string   `json:"method" jsonschema:"GET, HEAD, OPTIONS, POST, PUT, PATCH or DELETE (DELETE is closed by default)"`
	URL          string   `json:"url" jsonschema:"http(s) URL"`
	Headers      []string `json:"headers,omitempty" jsonschema:"request headers as 'Key: Value'"`
	Data         string   `json:"data,omitempty" jsonschema:"request body string (use only one of data, data_file, json_body, form)"`
	DataFile     string   `json:"data_file,omitempty" jsonschema:"local file path whose content is the request body"`
	JSONBody     string   `json:"json_body,omitempty" jsonschema:"JSON request body; sets Content-Type and Accept to application/json"`
	Form         []string `json:"form,omitempty" jsonschema:"multipart form fields key=value; a local file as key=@path"`
	Timeout      string   `json:"timeout,omitempty" jsonschema:"whole request time limit, e.g. 30s (default 30s)"`
	Follow       bool     `json:"follow,omitempty" jsonschema:"follow redirects (default: return the 3xx and Location as is)"`
	MaxRedirects int      `json:"max_redirects,omitempty" jsonschema:"maximum redirects to follow with follow (default 10)"`
	Insecure     bool     `json:"insecure,omitempty" jsonschema:"skip TLS certificate verification (a warning is added to the result)"`
	Output       string   `json:"output,omitempty" jsonschema:"local file path to write the whole body to; an existing file is never overwritten (refused before sending)"`
	MaxBody      int      `json:"max_body,omitempty" jsonschema:"maximum body bytes kept in the result (default 1048576); body.truncated tells when cut"`
	Include      bool     `json:"include,omitempty" jsonschema:"include status line and response headers in human output (the JSON result always has them)"`
	Fail         bool     `json:"fail,omitempty" jsonschema:"treat HTTP status 400 and above as an error (code http) instead of a successful result"`
}

// TCPSendInput is the input for the tcp_send tool.
type TCPSendInput struct {
	Address     string `json:"address" jsonschema:"host:port"`
	Send        string `json:"send,omitempty" jsonschema:"bytes to send: a string, or @path for a local file; omit to only measure the connection (or read a banner with recv)"`
	Recv        bool   `json:"recv,omitempty" jsonschema:"read a response even without send (SSH/SMTP banners)"`
	MaxBytes    int    `json:"max_bytes,omitempty" jsonschema:"maximum bytes to read (default 65536)"`
	Timeout     string `json:"timeout,omitempty" jsonschema:"connect time limit, e.g. 10s (default 10s)"`
	ReadTimeout string `json:"read_timeout,omitempty" jsonschema:"stop reading after this long without new bytes, e.g. 2s (default 2s); not an error"`
}

// UDPSendInput is the input for the udp_send tool.
type UDPSendInput struct {
	Address     string `json:"address" jsonschema:"host:port"`
	Send        string `json:"send" jsonschema:"datagram to send: a string, or @path for a local file"`
	Count       int    `json:"count,omitempty" jsonschema:"number of response datagrams to receive (default 1)"`
	MaxBytes    int    `json:"max_bytes,omitempty" jsonschema:"maximum bytes per datagram (default 65536)"`
	Timeout     string `json:"timeout,omitempty" jsonschema:"address resolution and socket setup time limit, e.g. 10s"`
	ReadTimeout string `json:"read_timeout,omitempty" jsonschema:"how long to wait for responses, e.g. 2s (default 2s); no response is timed_out, not an error"`
}

// TLSInspectInput is the input for the tls_inspect tool.
type TLSInspectInput struct {
	Address    string   `json:"address" jsonschema:"host:port (port defaults to 443)"`
	ServerName string   `json:"servername,omitempty" jsonschema:"server name for SNI and verification (default: the address host)"`
	ALPN       []string `json:"alpn,omitempty" jsonschema:"ALPN protocols to offer, e.g. [\"h2\", \"http/1.1\"]"`
	Timeout    string   `json:"timeout,omitempty" jsonschema:"connect+handshake time limit, e.g. 10s"`
}

// DNSLookupInput is the input for the dns_lookup tool.
type DNSLookupInput struct {
	Name    string `json:"name" jsonschema:"name to look up (an IP address for PTR)"`
	Type    string `json:"type,omitempty" jsonschema:"record type: A, AAAA, CNAME, MX, TXT, NS, SRV or PTR (default A)"`
	Server  string `json:"server,omitempty" jsonschema:"DNS server ip[:port] to ask directly (default: system resolver)"`
	Timeout string `json:"timeout,omitempty" jsonschema:"lookup time limit, e.g. 10s"`
}

// WebSocketInput is the input for the websocket tool.
type WebSocketInput struct {
	URL         string   `json:"url" jsonschema:"ws:// or wss:// URL"`
	Headers     []string `json:"headers,omitempty" jsonschema:"handshake headers as 'Key: Value'"`
	Send        []string `json:"send,omitempty" jsonschema:"messages to send in order: a string, or @path for a local file"`
	Binary      bool     `json:"binary,omitempty" jsonschema:"send the messages as binary frames"`
	Count       *int     `json:"count,omitempty" jsonschema:"number of messages to receive (default: the number sent); 0 with no send only checks the connection"`
	Subprotocol []string `json:"subprotocol,omitempty" jsonschema:"subprotocols to offer"`
	MaxBytes    int      `json:"max_bytes,omitempty" jsonschema:"maximum bytes kept per received message (default 65536)"`
	Timeout     string   `json:"timeout,omitempty" jsonschema:"whole time limit from connect to receive, e.g. 10s; not all received is timed_out, not an error"`
	Insecure    bool     `json:"insecure,omitempty" jsonschema:"skip TLS certificate verification (a warning is added to the result)"`
}

// RegisterAll registers every client-mcp tool on server, each invoking the
// client-cli binary at bin.
func RegisterAll(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "http_request",
		Description: "Send one HTTP(S) request (curl replacement) and return status, headers, body (base64 when not UTF-8, cut at max_body), per-phase timing and TLS info. " +
			"4xx/5xx are successful results unless fail. Redirects are not followed unless follow. output never overwrites an existing file. " +
			"Secret-looking header values (Authorization, Cookie, *token*, …) are redacted in the result; the body is not. " +
			"Method DELETE (`http DELETE` under client-cli)" + closedNote + " — when blocked nothing is sent",
	}, bin, func(in HTTPRequestInput) []string {
		args := []string{"http", strings.ToUpper(in.Method), in.URL}
		args = appendStrSlice(args, "--header", in.Headers)
		args = appendStr(args, "--data", in.Data)
		args = appendStr(args, "--data-file", in.DataFile)
		args = appendStr(args, "--json-body", in.JSONBody)
		args = appendStrSlice(args, "--form", in.Form)
		args = appendStr(args, "--timeout", in.Timeout)
		args = appendBool(args, "--follow", in.Follow)
		args = appendInt(args, "--max-redirects", in.MaxRedirects)
		args = appendBool(args, "--insecure", in.Insecure)
		args = appendStr(args, "--output", in.Output)
		args = appendInt(args, "--max-body", in.MaxBody)
		args = appendBool(args, "--include", in.Include)
		return appendBool(args, "--fail", in.Fail)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "tcp_send",
		Description: "Connect to host:port over TCP and measure connect time; optionally send bytes and read the reply (or read a banner with recv). " +
			"Reading ends at max_bytes, when the peer closes (closed_by_peer) or after read_timeout of silence — silence is not an error; non-UTF-8 bytes come back base64",
	}, bin, func(in TCPSendInput) []string {
		args := appendStr([]string{"tcp", in.Address}, "--send", in.Send)
		args = appendBool(args, "--recv", in.Recv)
		args = appendInt(args, "--max-bytes", in.MaxBytes)
		args = appendStr(args, "--timeout", in.Timeout)
		return appendStr(args, "--read-timeout", in.ReadTimeout)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "udp_send",
		Description: "Send one UDP datagram to host:port and receive up to count responses. " +
			"No response within read_timeout is a successful result with timed_out: true; an ICMP-refused port is a network error",
	}, bin, func(in UDPSendInput) []string {
		args := []string{"udp", in.Address, "--send", in.Send}
		args = appendInt(args, "--count", in.Count)
		args = appendInt(args, "--max-bytes", in.MaxBytes)
		args = appendStr(args, "--timeout", in.Timeout)
		return appendStr(args, "--read-timeout", in.ReadTimeout)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "tls_inspect",
		Description: "TLS handshake with host:port and return version, cipher, ALPN and the certificate chain (subject, issuer, SANs, validity, days_left). " +
			"A failed verification (expired, self-signed, name mismatch) is still a successful result with verified: false and verify_error; only a failed handshake is an error",
	}, bin, func(in TLSInspectInput) []string {
		args := appendStr([]string{"tls", in.Address}, "--servername", in.ServerName)
		if len(in.ALPN) > 0 {
			args = append(args, "--alpn", strings.Join(in.ALPN, ","))
		}
		return appendStr(args, "--timeout", in.Timeout)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "dns_lookup",
		Description: "Look up DNS records of one name (A, AAAA, CNAME, MX, TXT, NS, SRV, PTR), optionally asking a specific server. " +
			"No such name or record is a successful result with not_found: true; no answer/refusal/timeout is a network error",
	}, bin, func(in DNSLookupInput) []string {
		args := appendStr([]string{"dns", in.Name}, "--type", strings.ToUpper(in.Type))
		args = appendStr(args, "--server", in.Server)
		return appendStr(args, "--timeout", in.Timeout)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "websocket",
		Description: "Connect to a ws:// or wss:// URL, send messages in order and receive up to count messages. " +
			"Not all received within timeout is a successful result with timed_out: true; a server close is reported in closed; a refused upgrade (not 101) is an http error. " +
			"Secret-looking header values are redacted in the result",
	}, bin, func(in WebSocketInput) []string {
		args := appendStrSlice([]string{"ws", in.URL}, "--header", in.Headers)
		args = appendStrSlice(args, "--send", in.Send)
		args = appendBool(args, "--binary", in.Binary)
		if in.Count != nil {
			args = append(args, "--count", strconv.Itoa(*in.Count))
		}
		if len(in.Subprotocol) > 0 {
			args = append(args, "--subprotocol", strings.Join(in.Subprotocol, ","))
		}
		args = appendInt(args, "--max-bytes", in.MaxBytes)
		args = appendStr(args, "--timeout", in.Timeout)
		return appendBool(args, "--insecure", in.Insecure)
	})
}

// appendStr appends flag/value to args, skipping empty values.
func appendStr(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag, value)
}

// appendInt appends flag/value to args, skipping the zero value.
func appendInt(args []string, flag string, value int) []string {
	if value == 0 {
		return args
	}
	return append(args, flag, strconv.Itoa(value))
}

// appendBool appends flag to args when value is true.
func appendBool(args []string, flag string, value bool) []string {
	if !value {
		return args
	}
	return append(args, flag)
}

// appendStrSlice appends flag/value once per entry in values.
func appendStrSlice(args []string, flag string, values []string) []string {
	for _, v := range values {
		args = append(args, flag, v)
	}
	return args
}
