package config

import (
	"encoding/json"
	"os"
)

const configFileName = "/.gatorconfig.json"

type Config struct{
	DbURL           	string `json:"db_url"`
	CurrentUserName 	string `json:"current_user_name"`
}

func Read() (Config, error){
	conPath, err := getConfigFilePath()
	if err != nil{
		return Config{}, err
	}
	
	con, err := os.ReadFile(conPath)
	if err != nil {
		return Config{}, err
	}

	readConfig := Config{}
	if err = json.Unmarshal(con, &readConfig); err != nil{
		return Config{}, err
	}
	return readConfig, nil
}

func write(c Config) error{
	conPath, err := getConfigFilePath()
	if err != nil{
		return err
	}

	jsonData, err := json.Marshal(c)
	if err != nil{
		return err
	}

	if err = os.WriteFile(conPath, jsonData, 0666); err != nil{
		return err
	}

	return nil
}

func (c *Config) SetUser(user_name string) error{
	c.CurrentUserName = user_name

	if err := write(*c); err != nil{
		return err
	}

	return nil
}

func getConfigFilePath() (string, error){
	path, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	path = path + configFileName
	return path, nil
}