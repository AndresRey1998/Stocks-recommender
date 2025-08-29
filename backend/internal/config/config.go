package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port           string
	SwechBase      string
	SwechListPath  string
	SwechToken     string
	SwechPageSize  int
	CRDBConnString string
}

func getOr(k, def string) string {
	v := os.Getenv(k)
	if v == "" { return def }
	return v
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" { panic("missing env: " + k) }
	return v
}

func New() *Config {
	sizeStr := getOr("SWEC_API_PAGE_SIZE", "50")
	size, _ := strconv.Atoi(sizeStr)

	conn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		getOr("CRDB_USER", "root"),
		os.Getenv("CRDB_PASSWORD"),
		getOr("CRDB_HOST", "localhost"),
		getOr("CRDB_PORT", "26257"),
		getOr("CRDB_DATABASE", "stocks"),
		getOr("CRDB_SSLMODE", "disable"),
	)

	return &Config{
		Port:           getOr("API_PORT", "8080"),
		SwechBase:      getOr("SWEC_API_BASE", "https://api.karenai.click"),
		SwechListPath:  getOr("SWEC_API_LIST_PATH", "/swechallenge/list"),
		SwechToken:     mustEnv("SWEC_API_TOKEN"),
		SwechPageSize:  size,
		CRDBConnString: conn,
	}
}