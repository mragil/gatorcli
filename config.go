package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type config struct {
	DBUrl       string `json:"db_url"`
	CurrentUser string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Failed to get home directory")
	}
	return fmt.Sprintf("%v/%v", homeDir, configFileName), nil
}

func read() (config, error) {
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return config{}, err
	}

	configFile, err := os.Open(configFilePath)
	if err != nil {
		return config{}, fmt.Errorf("Failed to open config file: %v\n", err)
	}
	defer configFile.Close()

	byteValue, err := io.ReadAll(configFile)
	if err != nil {
		return config{}, fmt.Errorf("Failed to read file: %v\n", err)
	}

	var config config
	err = json.Unmarshal(byteValue, &config)
	if err != nil {
		return config, fmt.Errorf("Failed to parse JSON: %v\n", err)
	}

	return config, nil
}

func (c *config) setUser(userName string) error {
	c.CurrentUser = userName

	byteValue, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("Failed to convert JSON: %v\n", err)
	}

	configFilePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	errWrite := os.WriteFile(configFilePath, byteValue, 0644)
	if errWrite != nil {
		return fmt.Errorf("Failed to write config file: %v\n", errWrite)
	}

	return nil
}
