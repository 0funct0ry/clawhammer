// Package mcp is the embedded MCP server (SPEC §15, ADR 0015).
//
// Tools are declared once in a registry (tool.go); each names the REST
// operation it mirrors and the scopes it needs. The wrapper (call.go) is the
// only place that applies visibility, argument validation, output caps, error
// mapping and rate limiting, so a tool body only calls a service function.
package mcp
