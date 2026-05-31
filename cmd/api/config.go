package main

import (
	"os"
	"path/filepath"
)

func workflowDataDir() string {
	if v := os.Getenv("EXPERIA_DATA_DIR"); v != "" {
		return v
	}
	return filepath.Join("data", "workflows")
}

func executionDataPath() string {
	if v := os.Getenv("EXPERIA_EXECUTIONS_FILE"); v != "" {
		return v
	}
	return filepath.Join("data", "executions.json")
}
