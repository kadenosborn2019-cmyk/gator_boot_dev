package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL             string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

var start_config Config

func Read() (Config, error) {
	path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	// started slirping for quick implementation will change when needed for
	// spacific reads or performence
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	err = json.Unmarshal(data, &start_config)
	if err != nil {
		return Config{}, nil
	}

	return Config{}, nil
}

func (c *Config) SetUser() error {
	c.Current_user_name = "user"
	if err := write(*c); err != nil {
		return err
	}

	return nil
}

func getConfigFilePath() (string, error) {
	path, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configFilePath := path + configFileName

	return configFilePath, nil
}

func write(cfg Config) error {
	bytesCFG, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	err = os.WriteFile(configFileName, bytesCFG, 0644)
	if err != nil {
		return err
	}

	return nil
}
