package term

import "time"

// Idle reports how long the program has been silent.
func (s *Session) Idle() time.Duration {
	return time.Since(time.Unix(0, s.lastOut.Load()))
}

// Produced reports whether the program has written anything yet.
func (s *Session) Produced() bool {
	return s.produced.Load()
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
