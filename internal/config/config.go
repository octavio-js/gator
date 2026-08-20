package config

import (
	"encoding/json"
	"io"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (cfg Config, err error) {
	filePath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	jsonFile, err := os.Open(filePath)
	if err != nil {
		return Config{}, err
	}
	defer jsonFile.Close()

	bytes, err := io.ReadAll(jsonFile)
	if err != nil {
		return Config{}, err
	}

	var config Config
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}

func (c *Config) SetUser(username string) (err error) {
	c.CurrentUserName = username
	writeErr := write(*c)
	if writeErr != nil {
		return writeErr
	}

	return nil
}

func getConfigFilePath() (filePath string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	path := home + "/" + configFileName
	return path, err
}

func write(cfg Config) (err error) {
	data, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil {
		return err
	}

	filePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}
