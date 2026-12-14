package term

import "time"

// Idle reports how long the program has been silent.
func (s *Session) Idle() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Since(s.lastOut)
}

// Produced reports whether the program has written anything yet.
func (s *Session) Produced() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.produced
}

// WaitIdle waits until the program has been quiet for d, or timeout elapses.
// It returns as soon as the program exits, so a short lived program never
// blocks the caller for the full timeout.
func (s *Session) WaitIdle(d, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		select {
		case <-s.done:
			return nil
		default:
		}
		if s.Produced() && s.Idle() >= d {
			return nil
		}
		if !time.Now().Before(deadline) {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Done is closed when the program exits or its output closes.
func (s *Session) Done() <-chan struct{} {
	return s.done
}

// Close kills the program and releases the pty.
func (s *Session) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.mu.Unlock()
	if s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	return s.ptmx.Close()
}
