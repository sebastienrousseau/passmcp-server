// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-only

// Package server is an MCP server over stdio that exposes passmcp's
// diagnostics as tools, so an agent can evaluate an MCP server, or check an
// attestation about one, from inside the editor.
//
// It speaks newline-delimited JSON-RPC 2.0 on stdin and stdout, the stdio
// transport of the Model Context Protocol, and implements the handshake,
// ping and the tools methods. Every tool is read-only. Logs go to stderr,
// because stdout is the transport.
package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"satellion.com/passmcp-server/internal/runner"
)

// ProtocolVersions are the handshake revisions this server speaks, newest
// first. The 2026-07-28 revision has no handshake: a client on it calls
// server/discover instead and sends its protocol version and capabilities
// in every request's _meta.
var ProtocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26"}

// StatelessVersion is the revision that replaced initialize with
// server/discover.
const StatelessVersion = "2026-07-28"

// metaServerInfo is where 2026-07-28 carries the server's identity.
const metaServerInfo = "io.modelcontextprotocol/serverInfo"

// catalogTTL is how long a client may cache the tool list and the
// discovery result (SEP-2549). Both are fixed for the life of the process
// and the same for every caller, so they are public; an hour bounds how
// long a client keeps them across an upgrade.
const catalogTTL = time.Hour

// The _meta keys every 2026-07-28 request must carry.
const (
	metaProtocolVersion    = "io.modelcontextprotocol/protocolVersion"
	metaClientCapabilities = "io.modelcontextprotocol/clientCapabilities"
)

// Server answers MCP requests.
type Server struct {
	// Version is passmcp-server's own version, reported in serverInfo.
	Version string
	// Runner runs passmcp.
	Runner runner.Runner
	// Allow decides which endpoints passmcp may be pointed at.
	Allow Allowlist

	mu  sync.Mutex
	out io.Writer
	// handshook is set once initialize is answered: the connection is on a
	// handshake revision, whose requests carry no _meta.
	handshook bool
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// The JSON-RPC error codes this server returns.
const (
	codeParse          = -32700
	codeInvalidRequest = -32600
	codeNoMethod       = -32601
	codeInvalidParams  = -32602
)

// maxLine bounds one message. A tools/call carrying an attestation is the
// largest thing a client sends, and statements are tens of kilobytes.
const maxLine = 4 << 20

// Serve reads requests from in until it closes or ctx ends, answering each on
// out. Requests are answered in turn; a passmcp run can take a minute, and a
// client that wants two at once can start two servers.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	s.out, s.handshook = out, false
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64<<10), maxLine)
	for sc.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		s.handle(ctx, line)
	}
	if err := sc.Err(); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func (s *Server) handle(ctx context.Context, line []byte) {
	var req request
	if err := json.Unmarshal(line, &req); err != nil {
		s.send(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeParse, "parse error: " + err.Error()}})
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		if len(req.ID) > 0 {
			s.send(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeInvalidRequest, "not a JSON-RPC 2.0 request"}})
		}
		return
	}
	if len(req.ID) == 0 {
		return // a notification; none needs an answer
	}
	stateless, rerr := s.checkMeta(req)
	if rerr != nil {
		s.send(response{JSONRPC: "2.0", ID: req.ID, Error: rerr})
		return
	}
	result, rerr := s.dispatch(ctx, req)
	if rerr != nil {
		s.send(response{JSONRPC: "2.0", ID: req.ID, Error: rerr})
		return
	}
	if stateless {
		result = s.complete(result)
	}
	s.send(response{JSONRPC: "2.0", ID: req.ID, Result: result})
}

// checkMeta refuses a 2026-07-28 request whose _meta lacks the protocol
// version or the client's capabilities: the revision makes it malformed,
// and answering it would assume capabilities the client never declared.
// initialize, and a request without a protocol version on a connection
// that opened with initialize, are on a handshake revision and carry none.
// It reports whether the request is on 2026-07-28.
func (s *Server) checkMeta(req request) (bool, *rpcError) {
	if req.Method == "initialize" {
		return false, nil
	}
	var p struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	_ = json.Unmarshal(req.Params, &p)
	if _, ok := p.Meta[metaProtocolVersion]; s.handshook && !ok {
		return false, nil
	}
	for _, key := range []string{metaProtocolVersion, metaClientCapabilities} {
		if v, ok := p.Meta[key]; !ok || string(v) == "null" {
			return false, &rpcError{codeInvalidParams, "params._meta has no " + key + ", which every " + StatelessVersion + " request carries"}
		}
	}
	return true, nil
}

// complete stamps a 2026-07-28 result with the resultType the revision
// requires of every result, and names the server in its _meta. No method
// here asks the client for input, so every result is complete.
func (s *Server) complete(result any) any {
	var m map[string]json.RawMessage
	if b, err := json.Marshal(result); err != nil || json.Unmarshal(b, &m) != nil || m == nil {
		return result
	}
	var meta map[string]any
	_ = json.Unmarshal(m["_meta"], &meta)
	if meta == nil {
		meta = map[string]any{}
	}
	meta[metaServerInfo] = s.info()
	m["_meta"], _ = json.Marshal(meta)
	m["resultType"] = json.RawMessage(`"complete"`)
	return m
}

// info is the server's identity, as serverInfo carries it.
func (s *Server) info() map[string]any {
	return map[string]any{"name": "passmcp-server", "version": s.Version}
}

func (s *Server) dispatch(ctx context.Context, req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		version := ProtocolVersions[0]
		if slices.Contains(ProtocolVersions, p.ProtocolVersion) {
			version = p.ProtocolVersion
		}
		s.handshook = true
		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "passmcp-server", "version": s.Version},
			"instructions":    instructions,
		}, nil
	case "server/discover":
		return map[string]any{
			"supportedVersions": append([]string{StatelessVersion}, ProtocolVersions...),
			"capabilities":      map[string]any{"tools": map[string]any{"listChanged": false}},
			"instructions":      instructions,
			"_meta":             map[string]any{metaServerInfo: map[string]any{"name": "passmcp-server", "version": s.Version}},
			"ttlMs":             catalogTTL.Milliseconds(),
			"cacheScope":        "public",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": tools(), "ttlMs": catalogTTL.Milliseconds(), "cacheScope": "public"}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{codeInvalidParams, "tools/call needs a name and arguments: " + err.Error()}
		}
		call, ok := toolFuncs[p.Name]
		if !ok {
			return nil, &rpcError{codeInvalidParams, fmt.Sprintf("no such tool %q; tools/list names the three this server has", p.Name)}
		}
		if len(p.Arguments) == 0 {
			p.Arguments = json.RawMessage("{}")
		}
		return call(ctx, s, p.Arguments), nil
	default:
		return nil, &rpcError{codeNoMethod, "method not found: " + req.Method}
	}
}

func (s *Server) send(r response) {
	b, err := json.Marshal(r)
	if err != nil {
		b, _ = json.Marshal(response{JSONRPC: "2.0", ID: r.ID, Error: &rpcError{-32603, "internal error: " + err.Error()}})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.out.Write(append(b, '\n'))
}

const instructions = "Evaluates MCP servers with passmcp: passmcp_check evaluates an allowlisted endpoint " +
	"and returns the score and every failing check with its guidance; passmcp_verify_attestation checks a passmcp " +
	"attestation offline. Every tool is read-only, and passmcp never calls a mutating tool on the server it evaluates."
