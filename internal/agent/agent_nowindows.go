//go:build !windows
// +build !windows

package agent

func (s *Server) StartWindows() error {
	// Dummy for non-windows builds
	return nil
}
