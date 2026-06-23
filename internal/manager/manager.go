package manager

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// KeyInfo holds information about an SSH key
type KeyInfo struct {
	Name string
	Path string
}

// HostConfig holds information about an SSH host block
type HostConfig struct {
	Host         string
	IdentityFile string
	RawNodes     []ssh_config.Node
}

// Manager handles the business logic for SSH keys and config
type Manager struct {
	sshDir string
}

// NewManager creates a new Manager instance
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	sshDir := filepath.Join(homeDir, ".ssh")

	// Ensure .ssh exists
	if _, err := os.Stat(sshDir); os.IsNotExist(err) {
		err = os.Mkdir(sshDir, 0700)
		if err != nil {
			return nil, fmt.Errorf("failed to create .ssh directory: %w", err)
		}
	}

	return &Manager{
		sshDir: sshDir,
	}, nil
}

// ListKeys returns all available keys in ~/.ssh
func (m *Manager) ListKeys() ([]KeyInfo, error) {
	var keys []KeyInfo
	entries, err := os.ReadDir(m.sshDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		// Simple heuristic: if it has no extension, or has standard names, we treat it as a private key
		if !strings.HasSuffix(name, ".pub") && !strings.HasSuffix(name, "known_hosts") && name != "config" && name != "authorized_keys" {
			keys = append(keys, KeyInfo{
				Name: name,
				Path: filepath.Join(m.sshDir, name),
			})
		}
	}
	return keys, nil
}

// AddKey copies an existing key from sourcePath into ~/.ssh with the given name
func (m *Manager) AddKey(sourcePath string, name string) error {
	destPath := filepath.Join(m.sshDir, name)

	// Check if destination already exists
	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("key with name %s already exists", name)
	}

	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// DeleteKey removes a key from ~/.ssh (both private and public if exists)
func (m *Manager) DeleteKey(name string) error {
	privPath := filepath.Join(m.sshDir, name)
	pubPath := privPath + ".pub"

	err := os.Remove(privPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	os.Remove(pubPath) // Best effort for pub key
	return nil
}

// RenameKey renames a key in ~/.ssh (both private and public if exists)
func (m *Manager) RenameKey(oldName, newName string) error {
	oldPrivPath := filepath.Join(m.sshDir, oldName)
	newPrivPath := filepath.Join(m.sshDir, newName)

	if _, err := os.Stat(newPrivPath); err == nil {
		return fmt.Errorf("key with name %s already exists", newName)
	}

	err := os.Rename(oldPrivPath, newPrivPath)
	if err != nil {
		return err
	}

	// Try to rename pub key as well
	oldPubPath := oldPrivPath + ".pub"
	newPubPath := newPrivPath + ".pub"
	os.Rename(oldPubPath, newPubPath) // Best effort

	return nil
}

func (m *Manager) configPath() string {
	return filepath.Join(m.sshDir, "config")
}

// ListConfiguredHosts reads ~/.ssh/config and returns configured hosts and their IdentityFiles
func (m *Manager) ListConfiguredHosts() ([]HostConfig, error) {
	configPath := m.configPath()
	f, err := os.Open(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []HostConfig{}, nil
		}
		return nil, err
	}
	defer f.Close()

	cfg, err := ssh_config.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ssh config: %w", err)
	}

	var hosts []HostConfig
	for _, host := range cfg.Hosts {
		// Skip the default global block if it's completely empty of patterns (though usually it has '*')
		if len(host.Patterns) == 0 {
			continue
		}
		
		hostName := host.Patterns[0].String()
		if hostName == "" {
			continue
		}

		var identityFile string
		for _, node := range host.Nodes {
			if kv, ok := node.(*ssh_config.KV); ok {
				if strings.ToLower(kv.Key) == "identityfile" {
					identityFile = kv.Value
				}
			}
		}

		hosts = append(hosts, HostConfig{
			Host:         hostName,
			IdentityFile: identityFile,
			RawNodes:     host.Nodes,
		})
	}

	return hosts, nil
}

// AssignKeyToHost modifies ~/.ssh/config to set IdentityFile for a specific Host block
func (m *Manager) AssignKeyToHost(hostPattern, keyPath string) error {
	configPath := m.configPath()
	
	// Create if not exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		f, err := os.OpenFile(configPath, os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		f.Close()
	}

	f, err := os.Open(configPath)
	if err != nil {
		return err
	}
	cfg, err := ssh_config.Decode(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("failed to parse ssh config: %w", err)
	}

	foundHost := false
	for _, host := range cfg.Hosts {
		if len(host.Patterns) > 0 && host.Patterns[0].String() == hostPattern {
			foundHost = true
			foundKey := false
			for _, node := range host.Nodes {
				if kv, ok := node.(*ssh_config.KV); ok {
					if strings.ToLower(kv.Key) == "identityfile" {
						kv.Value = keyPath
						foundKey = true
					}
				}
			}
			if !foundKey {
				host.Nodes = append(host.Nodes, &ssh_config.KV{
					Key:   "IdentityFile",
					Value: keyPath,
					Comment: "",
				})
			}
			break
		}
	}

	if !foundHost {
		// Add new host block
		newPattern, _ := ssh_config.NewPattern(hostPattern)
		newHost := &ssh_config.Host{
			Patterns: []*ssh_config.Pattern{newPattern},
			Nodes: []ssh_config.Node{
				&ssh_config.KV{
					Key:   "IdentityFile",
					Value: keyPath,
				},
			},
		}
		cfg.Hosts = append(cfg.Hosts, newHost)
	}

	// Write back
	out, err := os.OpenFile(configPath, os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = out.WriteString(cfg.String())
	return err
}
