package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func Read() (Config, error) {
	path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	config_file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer config_file.Close()

	var data Config
	decoder := json.NewDecoder(config_file)
	if err := decoder.Decode(&data); err != nil {
		return Config{}, err
	}

	return data, nil

}

func (config *Config) SetUser(user string) error {
	config.CurrentUsername = user
	err := write(config)
	return err
}

func write(config *Config) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	config_file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer config_file.Close()

	_, err = config_file.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func getConfigFilePath() (string, error) {
	const configFileName = ".gatorconfig.json"
	homedir, err := os.UserHomeDir()
	if err != nil {
		return "", errors.New("Unable to find home directory")
	}

	return filepath.Join(homedir, configFileName), nil
}
