package term

import (
	"fmt"
	"strings"
)

// EncodeKeys turns key specs into the byte sequence a terminal program expects.
//
// Accepted forms: a single character ("a"), named keys ("enter", "tab", "escape",
// "up", "down", "left", "right", "home", "end", "pageup", "pagedown", "delete",
// "insert", "backspace", "f1".."f12") and modifier prefixes ("ctrl+c",
// "alt+x", "shift+tab").
func EncodeKeys(specs []string) (string, error) {
	var b strings.Builder
	for _, spec := range specs {
		seq, err := encodeKey(spec)
		if err != nil {
			return "", err
		}
		b.WriteString(seq)
	}
	return b.String(), nil
}

func encodeKey(spec string) (string, error) {
	raw := strings.TrimSpace(spec)
	if raw == "" {
		return "", fmt.Errorf("empty key spec")
	}
	ctrl, alt, shift := false, false, false
	for {
		lower := strings.ToLower(raw)
		switch {
		case strings.HasPrefix(lower, "ctrl+"):
			ctrl, raw = true, raw[len("ctrl+"):]
		case strings.HasPrefix(lower, "alt+"):
			alt, raw = true, raw[len("alt+"):]
		case strings.HasPrefix(lower, "shift+"):
			shift, raw = true, raw[len("shift+"):]
		default:
			goto done
		}
	}
done:
	if raw == "" {
		return "", fmt.Errorf("key spec %q has no key", spec)
	}
	if seq, ok := namedKey(raw); ok {
		if ctrl || alt {
			return "", fmt.Errorf("modifier is not supported for key %q", raw)
		}
		return seq, nil
	}
	runes := []rune(raw)
	if len(runes) != 1 {
		return "", fmt.Errorf("unknown key %q", spec)
	}
	r := runes[0]
	if ctrl {
		if r >= 'a' && r <= 'z' {
			r = r - 'a' + 1
		} else if r >= 'A' && r <= 'Z' {
			r = r - 'A' + 1
		} else if r == ' ' {
			r = 0
		} else {
			return "", fmt.Errorf("ctrl+%q is not a control character", raw)
		}
		return string(rune(r)), nil
	}
	if shift {
		if r >= 'a' && r <= 'z' {
			r -= 32
		}
	}
	if alt {
		return "\x1b" + string(r), nil
	}
	return string(r), nil
}

func namedKey(raw string) (string, bool) {
	switch strings.ToLower(raw) {
	case "enter", "return", "cr":
		return "\r", true
	case "tab":
		return "\t", true
	case "escape", "esc":
		return "\x1b", true
	case "space":
		return " ", true
	case "backspace", "bs":
		return "\x7f", true
	case "up":
		return "\x1b[A", true
	case "down":
		return "\x1b[B", true
	case "right":
		return "\x1b[C", true
	case "left":
		return "\x1b[D", true
	case "home":
		return "\x1b[H", true
	case "end":
		return "\x1b[F", true
	case "pageup":
		return "\x1b[5~", true
	case "pagedown":
		return "\x1b[6~", true
	case "delete", "del":
		return "\x1b[3~", true
	case "insert", "ins":
		return "\x1b[2~", true
	}
	if len(raw) == 2 && (raw[0] == 'f' || raw[0] == 'F') && raw[1] >= '1' && raw[1] <= '9' {
		return fmt.Sprintf("\x1b[%c", raw[1]+'P'), true
	}
	if len(raw) == 3 && (raw[0] == 'f' || raw[0] == 'F') && raw[1] == '1' && raw[2] >= '0' && raw[2] <= '2' {
		return fmt.Sprintf("\x1b[%c", raw[1]+'0'+raw[2]-'0'+'0'), true
	}
	return "", false
}
