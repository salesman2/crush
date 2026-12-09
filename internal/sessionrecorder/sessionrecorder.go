// Package sessionrecorder provides session recording and replay for Crush.
// Records all permission requests, tool calls, and results to JSONL files.
package sessionrecorder

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// RecordedEvent represents a single recorded event in a session.
type RecordedEvent struct {
	Timestamp time.Time              `json:"timestamp"`
	Type      string                 `json:"type"` // "permission", "tool_call", "tool_result", "agent_event"
	Data      map[string]interface{} `json:"data"`
}

// SessionRecorder records session events to a JSONL file.
type SessionRecorder struct {
	file      *os.File
	encoder   *json.Encoder
	sessionID string
}

// NewSessionRecorder creates a recorder that writes to the given path.
func NewSessionRecorder(sessionID string, path string) (*SessionRecorder, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &SessionRecorder{
		file:      f,
		encoder:   json.NewEncoder(f),
		sessionID: sessionID,
	}, nil
}

// Record writes an event to the recording file.
func (r *SessionRecorder) Record(eventType string, data map[string]interface{}) error {
	event := RecordedEvent{
		Timestamp: time.Now(),
		Type:      eventType,
		Data:      data,
	}
	return r.encoder.Encode(event)
}

// Close closes the recording file.
func (r *SessionRecorder) Close() error {
	return r.file.Close()
}

// RecordedSession is the full recording loaded from a JSONL file.
type RecordedSession struct {
	SessionID string          `json:"session_id"`
	Events    []RecordedEvent `json:"events"`
}

// LoadSession loads a recorded session from a JSONL file.
func LoadSession(path string) (*RecordedSession, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	session := &RecordedSession{}
	for _, line := range splitLines(data) {
		if len(line) == 0 {
			continue
		}
		var event RecordedEvent
		if err := json.Unmarshal(line, &event); err != nil {
			continue
		}
		session.Events = append(session.Events, event)
	}
	return session, nil
}

func splitLines(data []byte) [][]byte {
	var lines [][]byte
	start := 0
	for i, b := range data {
		if b == '\n' {
			lines = append(lines, data[start:i])
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, data[start:])
	}
	return lines
}

// Replayer replays a recorded session.
type Replayer struct {
	session *RecordedSession
	index   int
}

// NewReplayer creates a replayer for the given recorded session.
func NewReplayer(session *RecordedSession) *Replayer {
	return &Replayer{session: session}
}

// ReplayNext returns the next event to replay, or false if done.
func (r *Replayer) ReplayNext() (RecordedEvent, bool) {
	if r.index >= len(r.session.Events) {
		return RecordedEvent{}, false
	}
	event := r.session.Events[r.index]
	r.index++
	return event, true
}
