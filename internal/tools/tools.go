// Package tools defines the MCP tools of pgmcp.
//
// Tools depend on the MCP server wrapper and on small interfaces that the
// PostgreSQL layer satisfies; they do not import it.
//
// Implements: J-03@1/FR-05, J-03@1/FR-06, J-03@1/FR-07, J-03@1/FR-08, J-03@1/FR-10
//
// Follows: ADR-13@1, ADR-14@1
package tools

import (
	"context"
	"errors"
	"fmt"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"tideland.dev/go/pgmcp/internal/mcp"
)

// Info describes the connected PostgreSQL server.
//
// Implements: J-03@1/FR-06
//
// Follows: ADR-13@1, ADR-14@1
type Info struct {
	Version    string
	VersionNum int
	Database   string
	User       string
	TLS        bool
}

// Health reports the state of the database connection. It is satisfied by
// an adapter around the PostgreSQL pool.
//
// Implements: J-03@1/FR-06, J-03@1/FR-10
//
// Follows: ADR-14@1
type Health interface {
	// Health runs the health check and returns the server information.
	//
	// Implements: J-03@1/FR-06
	//
	// Follows: ADR-14@1
	Health(ctx context.Context) (Info, error)
}

// Classifier maps a provider error to a failure class name such as
// "authentication". It returns an empty string for unclassified errors.
//
// Implements: J-03@1/FR-08
//
// Follows: ADR-13@1
type Classifier func(err error) string

// ServerInfoName is the name of the server_info tool.
//
// Implements: J-03@1/FR-05, J-03@1/FR-07
//
// Follows: ADR-13@1
const ServerInfoName = "server_info"

// serverInfoInput is the empty argument set of server_info.
//
// Implements: J-03@1/FR-06
//
// Follows: ADR-13@1
type serverInfoInput struct{}

// ServerInfoOutput is the structured result of server_info.
//
// Implements: J-03@1/FR-06
//
// Follows: ADR-13@1
type ServerInfoOutput struct {
	PgMCPVersion         string `json:"pgmcp_version" jsonschema:"version of the pgmcp server"`
	PostgreSQLVersion    string `json:"postgresql_version" jsonschema:"server_version reported by PostgreSQL"`
	PostgreSQLVersionNum int    `json:"postgresql_version_num" jsonschema:"server_version_num reported by PostgreSQL"`
	Database             string `json:"database" jsonschema:"name of the connected database"`
	User                 string `json:"user" jsonschema:"session user of the connection"`
	TLS                  bool   `json:"tls" jsonschema:"whether the connection uses TLS"`
	ReadOnly             bool   `json:"read_only" jsonschema:"whether the session is read-only; always true"`
}

// Register adds all tools to the server. version is the pgmcp version,
// health provides the database state and classify names failure classes.
//
// Implements: J-03@1/FR-05, J-03@1/FR-06, J-03@1/FR-07, J-03@1/FR-08
//
// Satisfies: J-03@1/AC-04, J-03@1/AC-05, J-03@1/AC-06
//
// Follows: ADR-13@1
func Register(s *mcp.Server, version string, health Health, classify Classifier) {
	f := false
	tool := &sdk.Tool{
		Name:        ServerInfoName,
		InputSchema: map[string]any{"type": "object", "additionalProperties": false},
		Description: "Report the pgmcp version and the state of the PostgreSQL connection " +
			"(server version, database, session user, TLS, read-only). Use it first to " +
			"check that the server is connected and which PostgreSQL it talks to.",
		Annotations: &sdk.ToolAnnotations{
			Title:           "Server information",
			ReadOnlyHint:    true,
			DestructiveHint: &f,
			IdempotentHint:  true,
			OpenWorldHint:   &f,
		},
	}
	sdk.AddTool(s.SDK(), tool, func(ctx context.Context, _ *sdk.CallToolRequest, _ serverInfoInput) (*sdk.CallToolResult, ServerInfoOutput, error) {
		info, err := health.Health(ctx)
		if err != nil {
			return failure(err, classify), ServerInfoOutput{}, nil
		}
		return nil, ServerInfoOutput{
			PgMCPVersion:         version,
			PostgreSQLVersion:    info.Version,
			PostgreSQLVersionNum: info.VersionNum,
			Database:             info.Database,
			User:                 info.User,
			TLS:                  info.TLS,
			ReadOnly:             true,
		}, nil
	})
}

// failure converts a provider error into a tool result with isError set
// and a message that names only the failure class.
//
// Implements: J-03@1/FR-08
//
// Satisfies: J-03@1/AC-06
//
// Follows: ADR-13@1
func failure(err error, classify Classifier) *sdk.CallToolResult {
	class := ""
	if classify != nil {
		class = classify(err)
	}
	msg := "database check failed"
	switch {
	case class != "":
		msg = fmt.Sprintf("database check failed: %s error", class)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		msg = "database check failed: request cancelled or timed out"
	}
	return &sdk.CallToolResult{
		IsError: true,
		Content: []sdk.Content{&sdk.TextContent{Text: msg}},
	}
}
