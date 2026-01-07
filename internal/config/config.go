package config

import (
	"encoding/json"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func (cfg Config) Setuser(name string) {
	cfg.CurrentUsername = name
	if err := write(cfg); err != nil {
		return
	}

}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	location, err := getFileConfig()
	if err != nil {
		return err
	}

	if err := os.WriteFile(location, data, 0666); err != nil {
		return err
	}

	return nil

}

func getFileConfig() (string, error) {
	data, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	location := data + "/" + configFileName

	return location, nil
}

func Read() (Config, error) {
	dataLocation, _ := getFileConfig()

	readJson, _ := os.ReadFile(dataLocation)

	var jsonData Config
	if err := json.Unmarshal(readJson, &jsonData); err != nil {
		return Config{}, err
	}

	return jsonData, nil

}
