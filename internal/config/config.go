package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Environment struct {
	Name string
	File string
}

type Config struct {
	BaseEnv      string
	Environments []Environment
}

func Default(baseEnv string) Config {
	return Config{BaseEnv: baseEnv, Environments: []Environment{}}
}

func (c Config) Save(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := fmt.Fprintln(file, "version = 1"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "base_env = %s\n\n", strconv.Quote(c.BaseEnv)); err != nil {
		return err
	}
	for _, item := range c.Environments {
		if _, err := fmt.Fprintf(file, "[[environment]]\nname = %s\nfile = %s\n\n", strconv.Quote(item.Name), strconv.Quote(item.File)); err != nil {
			return err
		}
	}
	return nil
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	cfg := Default(".env")
	var current *Environment
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || line == "version = 1" {
			continue
		}
		if line == "[[environment]]" {
			cfg.Environments = append(cfg.Environments, Environment{})
			current = &cfg.Environments[len(cfg.Environments)-1]
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("invalid config line: %q", line)
		}
		decoded, err := strconv.Unquote(strings.TrimSpace(value))
		if err != nil {
			return Config{}, fmt.Errorf("invalid value for %s: %w", strings.TrimSpace(key), err)
		}
		switch strings.TrimSpace(key) {
		case "base_env":
			if current != nil {
				return Config{}, errors.New("base_env must appear before environment entries")
			}
			cfg.BaseEnv = decoded
		case "name", "file":
			if current == nil {
				return Config{}, fmt.Errorf("environment field %q appears before [[environment]]", strings.TrimSpace(key))
			}
			if strings.TrimSpace(key) == "name" {
				current.Name = decoded
			} else {
				current.File = decoded
			}
		default:
			return Config{}, fmt.Errorf("unknown config field %q", strings.TrimSpace(key))
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(cfg.BaseEnv) == "" {
		return Config{}, errors.New("base_env must not be empty")
	}
	for _, item := range cfg.Environments {
		if item.Name == "" || item.File == "" {
			return Config{}, errors.New("each environment requires name and file")
		}
	}
	return cfg, nil
}
