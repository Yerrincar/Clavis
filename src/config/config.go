package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr             string
	MaxBytes         int64
	ReadTimeout      time.Duration
	SnapshotPath     string
	SnapshotInterval time.Duration
	ExpireInterval   time.Duration
}

func LoadConfig() (*Config, error) {

	cfg := Config{}

	f, err := os.Open("clavis.conf")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		key, val, ok := strings.Cut(line, " ")
		if !ok {
			return nil, fmt.Errorf("invalid syntax on line %d", lineNum)
		}

		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)

		switch key {
		case "address":
			cfg.Addr = val
		case "maxbytes":
			maxBytes, err := parseBytes(val)
			if err != nil {
				return nil, err
			}
			if maxBytes > uint64(1<<63-1) {
				return nil, fmt.Errorf("maxbytes on line %d exceeds the maximum supported value", lineNum)
			}
			cfg.MaxBytes = int64(maxBytes)
		case "read-timeout":
			cfg.ReadTimeout, err = time.ParseDuration(val)
			if err != nil {
				return nil, err
			}
			if cfg.ReadTimeout <= 0 {
				return nil, fmt.Errorf("read-timeout on line %d must be greater than zero", lineNum)
			}
		case "snapshot-path":
			cfg.SnapshotPath = val
		case "snapshot-interval":
			cfg.SnapshotInterval, err = time.ParseDuration(val)
			if err != nil {
				return nil, err
			}
		case "expire-interval":
			cfg.ExpireInterval, err = time.ParseDuration(val)
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unknown config key %q on line %d", key, lineNum)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading clavis.conf: %w", err)
	}
	return &cfg, nil
}

func parseBytes(s string) (uint64, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, fmt.Errorf("valor vacío")
	}

	var multiplier uint64 = 1
	switch {
	case strings.HasSuffix(s, "gb"):
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "gb")
	case strings.HasSuffix(s, "mb"):
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, "mb")
	case strings.HasSuffix(s, "kb"):
		multiplier = 1024
		s = strings.TrimSuffix(s, "kb")
	case strings.HasSuffix(s, "b"):
		multiplier = 1
		s = strings.TrimSuffix(s, "b")
	}

	num, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("número inválido: %w", err)
	}
	if num > ^uint64(0)/multiplier {
		return 0, fmt.Errorf("byte value overflows uint64")
	}

	return num * multiplier, nil
}
