package config

import (
	"os"
	"strings"
)

type Config struct {
	Port         string
	Env          string
	GeminiAPIKey string
	AllowedGames []string
}

func Load() *Config {
	return &Config{
		Port:         getEnv("PORT", "8080"),
		Env:          getEnv("ENV", "development"),
		GeminiAPIKey: getEnv("GEMINI_API_KEY", ""),
		AllowedGames: parseAllowedGames(getEnv("ALLOWED_GAMES", "")),
	}
}

func parseAllowedGames(games string) []string {
	if games == "" {
		return nil
	}
	var result []string
	for _, g := range strings.Split(games, ",") {
		g = strings.TrimSpace(g)
		if g != "" {
			result = append(result, g)
		}
	}
	return result
}

func (c *Config) IsGameAllowed(game string) bool {
	if c.AllowedGames == nil || len(c.AllowedGames) == 0 {
		return false
	}
	gameLower := strings.ToLower(game)
	for _, allowed := range c.AllowedGames {
		if strings.ToLower(allowed) == gameLower {
			return true
		}
	}
	return false
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
