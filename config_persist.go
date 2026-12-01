package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

var viperMu sync.RWMutex

func shutupandtypeConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "shutupandtype", "config.yaml")
}

func setSmartModeAndPersist(enable bool) error {
	return setBoolAndPersist("smart_mode", enable)
}

func setScreenContextAndPersist(enable bool) error {
	return setBoolAndPersist("screen_context", enable)
}

// setBoolAndPersist updates the runtime value and writes only this key to the
// config file. viper.WriteConfig is avoided on purpose: it dumps every key,
// defaults included, which freezes today's defaults into the user's file.
func setBoolAndPersist(key string, value bool) error {
	viperMu.Lock()
	defer viperMu.Unlock()
	viper.Set(key, value)
	path := viper.ConfigFileUsed()
	if path == "" {
		path = shutupandtypeConfigPath()
	}
	if path == "" {
		return os.ErrInvalid
	}
	return setConfigKeyInFile(path, key, value)
}

// setConfigKeyInFile sets a top-level bool key in a YAML file, keeping other
// keys, their formatting and comments. The file is created if missing.
func setConfigKeyInFile(path, key string, value bool) error {
	// Write through symlinks (e.g. a config kept in a dotfiles repo).
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	var doc yaml.Node
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
	case os.IsNotExist(err):
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
	default:
		return err
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: top level is not a mapping", path)
	}
	val := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(value)}
	updated := false
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == key {
			val.LineComment = root.Content[i+1].LineComment
			root.Content[i+1] = val
			updated = true
			break
		}
	}
	if !updated {
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, val)
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
