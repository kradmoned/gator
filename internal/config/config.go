// Package config is responsible for reading and writing the json config
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Dburl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	configPath, err := getConfigFilePath()
	file, err := os.Open(configPath)
	if err != nil {
		return Config{}, err
	}
	decoder := json.NewDecoder(file)
	var config Config
	err = decoder.Decode(&config)
	if err != nil {
		return config, err
	}
	return config, nil
}

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	configPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	configJson, err := json.Marshal(*c)
	if err != nil {
		return err
	}
	err = os.WriteFile(configPath, configJson, 0600)
	if err != nil {
		return err
	}
	return nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configpath := filepath.Join(homeDir, ".gatorconfig.json")
	return configpath, nil
}
