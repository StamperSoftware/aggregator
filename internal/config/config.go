package config

import (
    "fmt"
    "os"
    "encoding/json"
)
const configName = ".gatorconfig.json"

type Config struct {
    DbURL string `json:"db_url"`
    CurrentUserName string `json:"current_user_name"`
}

func getConfigPath() (string, error) {
    
    homeDir, err := os.UserHomeDir()
    if err != nil {
        return "", err
    }

    return fmt.Sprintf("%s/Documents/boot.dev/aggregator/%s", homeDir, configName), nil
}

func Read() Config {
    
    configPath, err := getConfigPath()
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
    
    configData, err := os.ReadFile(configPath)
    config := Config{}

    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
    err = json.Unmarshal(configData, &config)
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
    
    return config
}

func(c *Config) SetUser(name string) {
    
    configPath, err := getConfigPath()
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
    
    c.CurrentUserName = name
    configFile, err := os.OpenFile(configPath, os.O_RDWR, 0644)
    
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
    defer configFile.Close()

    marshal, err := json.Marshal(c)
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }     
    _, err = configFile.Write(marshal)
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}


