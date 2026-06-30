// Package mcp implements the doc-serve-mcp Model Context Protocol server.
//
// The server communicates over stdio and exposes tools for answering questions
// and searching indexed markdown documentation.
package mcp

// Server metadata exposed to MCP clients.
const (
	// ServerName is the MCP implementation name reported to clients.
	ServerName = "doc-serve-mcp"

	// ServerVersion is the MCP implementation version reported to clients.
	ServerVersion = "0.1.0"
)

// DefaultSearchLimit is used when search_docs does not receive a limit.
const DefaultSearchLimit = 20
