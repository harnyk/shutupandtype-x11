package main

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/spf13/viper"
)

var viperMu sync.RWMutex

func shutupandtypeConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "shutupandtype", "config.yaml")
}

func persistViperConfigUnlocked() error {
	path := viper.ConfigFileUsed()
	if path == "" {
		path = shutupandtypeConfigPath()
		if path == "" {
			return os.ErrInvalid
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		viper.SetConfigFile(path)
	}
	if viper.ConfigFileUsed() != "" {
		return viper.WriteConfig()
	}
	return viper.SafeWriteConfigAs(path)
}

func persistViperConfig() error {
	viperMu.Lock()
	defer viperMu.Unlock()
	return persistViperConfigUnlocked()
}

func setSmartModeAndPersist(enable bool) error {
	return setBoolAndPersist("smart_mode", enable)
}

func setScreenContextAndPersist(enable bool) error {
	return setBoolAndPersist("screen_context", enable)
}

func setBoolAndPersist(key string, value bool) error {
	viperMu.Lock()
	defer viperMu.Unlock()
	viper.Set(key, value)
	return persistViperConfigUnlocked()
}
