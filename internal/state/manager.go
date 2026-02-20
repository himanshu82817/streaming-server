package state

import (
	"log"
	"sync"
	"os/exec"
)

// Stream represents a single active live stream.
// It starts with a capital 'S', so it is public (exported) to other packages.
type Stream struct {
	StreamID string
	IsActive bool
	Cmd *exec.Cmd
}

// Manager holds the thread-safe map of active streams.
type Manager struct {
	mu            sync.Mutex
	activeStreams map[string]Stream
}

// NewManager creates and returns a new initialized Manager.
func NewManager() *Manager {
	return &Manager{
		// In Go, maps must be initialized with make() before you can write to them.
		activeStreams: make(map[string]Stream),
	}
}

// AddStream safely adds a new stream to the map.
func (m *Manager) AddStream(streamID string, cmd *exec.Cmd) {
	m.mu.Lock()
	defer m.mu.Unlock() // Guarantees the lock is released when the function exits

	m.activeStreams[streamID] = Stream{
		StreamID: streamID,
		IsActive: true,
		Cmd: cmd,
	}
	
	log.Printf("State: Stream %s added with PID %d. Total active: %d\n", streamID, cmd.Process.Pid, len(m.activeStreams))
}

// RemoveStream safely deletes a stream from the map when a user disconnects.
func (m *Manager) RemoveStream(streamID string) *exec.Cmd{
	m.mu.Lock()
	defer m.mu.Unlock()


	// Check if the stream exists before trying to remove it
	stream, exists := m.activeStreams[streamID]
	if !exists {
		log.Printf("State: Tried to remove non-existent stream %s\n", streamID)
		return nil
	}
	// 'delete' is a built-in Go function to remove a key from a map safely.
	delete(m.activeStreams, streamID)
	
	log.Printf("State: Stream %s removed. Total active: %d\n", streamID, len(m.activeStreams))
	// Return the process pointer to the caller
	return stream.Cmd
}