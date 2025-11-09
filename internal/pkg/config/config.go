package config

import (
	"ModuGin/internal/pkg/jwt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	filename string
}

// NewConfig creates a new Config loader. filename can be ".env" or a path to an env file.
func NewConfig(filename string) Config {
	return Config{filename: filename}
}

// Initialize loads environment variables from the provided file (if it exists).
// If the file doesn't exist the loader will continue and rely on the process environment.
func (c *Config) Initialize() error {
	file := c.filename
	if file == "" {
		file = ".env"
	}

	// load .env if present; ignore error if file is missing
	if _, err := os.Stat(file); err == nil {
		if err := godotenv.Load(file); err != nil {
			return err
		}
	}
	return nil
}

func toEnvKey(key string) string {
	// convert keys like "server.port" to "SERVER_PORT"
	k := strings.ReplaceAll(key, ".", "_")
	k = strings.ToUpper(k)
	return k
}

func checkKey(key string) {
	envKey := toEnvKey(key)
	if val, ok := os.LookupEnv(envKey); !ok || val == "" {
		log.Fatalf("Configuration key %s (env %s) not found; aborting\n", key, envKey)
		os.Exit(1)
	}
}

func GetString(key string) string {
	checkKey(key)
	return os.Getenv(toEnvKey(key))
}

func GetInt(key string) int {
	checkKey(key)
	v := os.Getenv(toEnvKey(key))
	i, err := strconv.Atoi(v)
	if err != nil {
		log.Fatalf("Configuration key %s is not an int: %v\n", key, err)
		os.Exit(1)
	}
	return i
}

func GetBool(key string) bool {
	checkKey(key)
	v := os.Getenv(toEnvKey(key))
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Fatalf("Configuration key %s is not a bool: %v\n", key, err)
		os.Exit(1)
	}
	return b
}

func GetJWTService() jwt.JWT {
	signatureKey := GetString("jwt.signature_key")
	if signatureKey == "" {
		panic("JWT signature key not found in configuration")
	}
	return jwt.NewJWTImpl(signatureKey, 7)
}
