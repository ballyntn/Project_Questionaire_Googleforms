package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config represents application + database configuration sourced from the environment.
type Config struct {
	AppHost        string
	AppPort        string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	DefaultAnswer  string
	EnvFilesLoaded []string
}

// Load reads configuration from .env style files followed by the process environment.
func Load(paths ...string) (*Config, error) {
	loaded, err := loadEnvFiles(paths...)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppHost:       getenv("APP_HOST", "0.0.0.0"),
		AppPort:       getenv("APP_PORT", "1112"),
		DBHost:        mustGetenv("DB_HOST"),
		DBPort:        mustGetenv("DB_PORT"),
		DBUser:        mustGetenv("DB_USER"),
		DBPassword:    mustGetenv("DB_PASSWORD"),
		DBName:        mustGetenv("DB_NAME"),
		DBSSLMode:     getenv("DB_SSLMODE", "require"),
		DefaultAnswer: getenv("DEFAULT_EMPTY_VALUE", "-"),
	}

	cfg.EnvFilesLoaded = loaded

	return cfg, nil
}

// ServerAddress returns the HTTP listen address.
func (c *Config) ServerAddress() string {
	return fmt.Sprintf("%s:%s", c.AppHost, c.AppPort)
}

// DatabaseURL builds a PostgreSQL DSN.
func (c *Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
		c.DBSSLMode,
	)
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func mustGetenv(key string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		panic(fmt.Sprintf("environment variable %s is required", key))
	}
	return value
}

func loadEnvFiles(paths ...string) ([]string, error) {
	var loaded []string
	for _, path := range paths {
		if path == "" {
			continue
		}
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return loaded, fmt.Errorf("checking %s: %w", path, err)
		}

		f, err := os.Open(path)
		if err != nil {
			return loaded, fmt.Errorf("open %s: %w", path, err)
		}

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			value = strings.Trim(value, `"'`)
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
		if err := scanner.Err(); err != nil {
			_ = f.Close()
			return loaded, fmt.Errorf("scan %s: %w", path, err)
		}
		_ = f.Close()
		loaded = append(loaded, path)
	}
	return loaded, nil
}

