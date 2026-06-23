package agent

import (
	"crypto/x509"
	"encoding/pem"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

type Server struct {
	agent.Agent
	listener net.Listener
}

func NewServer() *Server {
	return &Server{
		Agent: agent.NewKeyring(),
	}
}

// LoadKeys loads typical SSH keys from ~/.ssh
func (s *Server) LoadKeys() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	sshDir := filepath.Join(homeDir, ".ssh")

	entries, err := os.ReadDir(sshDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No .ssh dir is fine
		}
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Common private key names
		if strings.HasPrefix(name, "id_") && !strings.HasSuffix(name, ".pub") {
			keyPath := filepath.Join(sshDir, name)
			
			keyBytes, err := os.ReadFile(keyPath)
			if err != nil {
				log.Printf("Failed to read key %s: %v", keyPath, err)
				continue
			}

			// Parse PEM block
			block, _ := pem.Decode(keyBytes)
			if block == nil {
				continue
			}

			// If it's encrypted, we skip it for auto-load unless we want to prompt (complex in background).
			// For this basic agent, we try to parse it directly.
			if x509.IsEncryptedPEMBlock(block) {
				log.Printf("Key %s is encrypted. Skipping auto-load.", name)
				continue
			}

			key, err := ssh.ParseRawPrivateKey(keyBytes)
			if err != nil {
				log.Printf("Failed to parse private key %s: %v", keyPath, err)
				continue
			}

			addedKey := agent.AddedKey{
				PrivateKey: key,
				Comment:    name,
			}

			err = s.Agent.Add(addedKey)
			if err != nil {
				log.Printf("Failed to add key %s to agent: %v", name, err)
			} else {
				log.Printf("Loaded key: %s", name)
			}
		}
	}
	return nil
}

func (s *Server) StartUnix(socketPath string) error {
	// Remove existing socket if it exists
	if _, err := os.Stat(socketPath); err == nil {
		os.Remove(socketPath)
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}
	s.listener = listener

	log.Printf("SSH agent listening on unix socket: %s", socketPath)

	go s.serve()
	return nil
}

func (s *Server) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Printf("Agent listener accept error: %v", err)
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			err := agent.ServeAgent(s.Agent, c)
			if err != nil {
				log.Printf("Agent connection error: %v", err)
			}
		}(conn)
	}
}

func (s *Server) Stop() {
	if s.listener != nil {
		s.listener.Close()
	}
}
