// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package tools registers one MCP tool per weather-cli command. The Open-Meteo
// API is read-only, so no tool needs a refusal stub; the one closed path, the
// api command's POST, PUT and PATCH, is decided by weather-cli's allow list.
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every weather-mcp tool on s, each invoking the
// weather-cli binary at bin. auth is not a tool: the optional commercial key is
// configuration (config verbs, WEATHER_CLI_APIKEY), not something an agent sets.
func RegisterAll(s *mcp.Server, bin string) {
	registerWeather(s, bin)
	registerGeocode(s, bin)
	registerAPI(s, bin)
}
