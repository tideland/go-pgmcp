// Package mcp builds the MCP server and runs it over transports.
//
// It encapsulates the official MCP Go SDK and knows nothing about
// PostgreSQL; tools are registered by other packages.
//
// Implements: J-03@1/FR-03, J-03@1/FR-04, J-03@1/FR-10, J-03@1/FR-11
//
// Follows: ADR-11@1, ADR-12@1, ADR-14@1
package mcp

import (
	"context"
	"io"
	"log/slog"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Name is the server name reported to clients.
//
// Implements: J-03@1/FR-04
//
// Follows: ADR-12@1
const Name = "pgmcp"

// Server is the MCP server of pgmcp.
//
// Implements: J-03@1/FR-04, J-03@1/FR-10
//
// Follows: ADR-11@1, ADR-14@1
type Server struct {
	sdk    *sdk.Server
	logger *slog.Logger
}

// New creates a server that identifies itself as pgmcp with the given
// version. The SDK default logging capability is switched off; tools and
// resources are advertised without listChanged and subscribe. Lifecycle
// events are logged to logger.
//
// Implements: J-03@1/FR-04, J-03@1/FR-11, J-04@1/FR-08
//
// Satisfies: J-03@1/AC-03
//
// Follows: ADR-11@1, ADR-12@1
func New(version string, logger *slog.Logger) *Server {
	s := &Server{
		sdk:    sdk.NewServer(&sdk.Implementation{Name: Name, Version: version}, &sdk.ServerOptions{Logger: logger, Capabilities: &sdk.ServerCapabilities{Tools: &sdk.ToolCapabilities{}, Resources: &sdk.ResourceCapabilities{}}}),
		logger: logger,
	}
	s.sdk.AddReceivingMiddleware(s.logHandshake)
	return s
}

// SDK returns the underlying SDK server for tool registration.
//
// Implements: J-03@1/FR-10
//
// Follows: ADR-11@1, ADR-14@1
func (s *Server) SDK() *sdk.Server {
	return s.sdk
}

// Run serves one session on the transport until the client disconnects or
// ctx is cancelled.
//
// Implements: J-03@1/FR-01, J-03@1/FR-09
//
// Satisfies: J-03@1/AC-07
//
// Follows: ADR-12@1, ADR-14@1
func (s *Server) Run(ctx context.Context, t sdk.Transport) error {
	return s.sdk.Run(ctx, t)
}

// RunStdio serves one session over the given input and output streams,
// which are stdin and stdout of the process in production. The input is
// not closed by Run.
//
// Implements: J-03@1/FR-01, J-03@1/FR-02
//
// Satisfies: J-03@1/AC-01, J-03@1/AC-02
//
// Follows: ADR-12@1, ADR-14@1
func (s *Server) RunStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	return s.Run(ctx, &sdk.IOTransport{Reader: io.NopCloser(in), Writer: nopWriteCloser{out}})
}

// nopWriteCloser adds a no-op Close to a writer so that the process
// output stream is never closed by the transport.
//
// Implements: J-03@1/FR-02
//
// Follows: ADR-12@1
type nopWriteCloser struct {
	io.Writer
}

// Close does nothing.
//
// Implements: J-03@1/FR-02
//
// Follows: ADR-12@1
func (nopWriteCloser) Close() error { return nil }

// logHandshake logs the negotiated protocol version of an initialize
// exchange at info level and every other request method at debug level.
// Request parameters are never logged.
//
// Implements: J-03@1/FR-11
//
// Follows: ADR-14@1
func (s *Server) logHandshake(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		res, err := next(ctx, method, req)
		if init, ok := res.(*sdk.InitializeResult); ok && err == nil {
			s.logger.Info("client connected", "protocol", init.ProtocolVersion)
		} else {
			s.logger.Debug("request", "method", method, "failed", err != nil)
		}
		return res, err
	}
}
