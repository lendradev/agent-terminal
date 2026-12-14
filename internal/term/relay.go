package term

// relay drains the emulator's reply channel.
//
// The emulator answers terminal queries (foreground and background color,
// device attributes, cursor position) by writing to an internal pipe. When
// nothing reads that pipe the write blocks forever, the emulator call never
// returns, and the session freezes while holding the emulator lock. Draining
// it here is what a real terminal does.
func (s *Session) relay() {
	buf := make([]byte, 4096)
	for {
		n, err := s.emu.Read(buf)
		if n > 0 {
			reply := make([]byte, n)
			copy(reply, buf[:n])
			select {
			case s.replies <- reply:
			default:
				// The program is not keeping up. Dropping a reply is
				// better than blocking here, because blocking would stall
				// the emulator and freeze the whole session.
			}
		}
		if err != nil {
			close(s.replies)
			return
		}
	}
}

// answer passes the emulator replies on to the program.
//
// The write happens in its own goroutine so a program that stops reading its
// input cannot stall the relay, which would stall the emulator in turn.
func (s *Session) answer() {
	for reply := range s.replies {
		_, _ = s.ptmx.Write(reply)
	}
}
