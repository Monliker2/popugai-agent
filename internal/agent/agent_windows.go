//go:build windows
// +build windows

package agent

import (
	"log"
	"net"

	"golang.org/x/crypto/ssh/agent"
	"gopkg.in/natefinch/npipe.v2"
)

const WindowsPipeName = `\\.\pipe\openssh-ssh-agent`

func (s *Server) StartWindows() error {
	listener, err := npipe.Listen(WindowsPipeName)
	if err != nil {
		return err
	}
	s.listener = listener

	log.Printf("SSH agent listening on named pipe: %s", WindowsPipeName)

	go s.serveWindows()
	return nil
}

func (s *Server) serveWindows() {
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
