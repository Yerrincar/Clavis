package config

import (
	"bufio"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLoadConfigRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		wantErr  string
	}{
		{
			name:     "unknown key",
			contents: "unknown value\n",
			wantErr:  "unknown config key",
		},
		{
			name:     "zero read timeout",
			contents: "read-timeout 0s\n",
			wantErr:  "read-timeout",
		},
		{
			name:     "negative read timeout",
			contents: "read-timeout -1s\n",
			wantErr:  "read-timeout",
		},
		{
			name:     "maxbytes exceeds int64",
			contents: "maxbytes 9223372036854775808b\n",
			wantErr:  "maximum supported value",
		},
		{
			name:     "maxbytes multiplication overflows",
			contents: "maxbytes 18446744073709551615kb\n",
			wantErr:  "overflows uint64",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writeConfig(t, test.contents)

			if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("LoadConfig() error = %v, want containing %q", err, test.wantErr)
			}
		})
	}
}

func TestLoadConfigReportsScannerError(t *testing.T) {
	writeConfig(t, strings.Repeat("x", bufio.MaxScanTokenSize+1))

	if _, err := LoadConfig(); err == nil {
		t.Fatal("LoadConfig() accepted a line exceeding the scanner limit")
	}
}

func TestLoadConfigAcceptsMaximumInt64Bytes(t *testing.T) {
	writeConfig(t, "maxbytes 9223372036854775807b\nread-timeout 1s\n")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.MaxBytes != int64(1<<63-1) {
		t.Fatalf("MaxBytes = %d, want %d", cfg.MaxBytes, int64(1<<63-1))
	}
	if cfg.ReadTimeout != time.Second {
		t.Fatalf("ReadTimeout = %v, want %v", cfg.ReadTimeout, time.Second)
	}
}

func writeConfig(t *testing.T, contents string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile("clavis.conf", []byte(contents), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
