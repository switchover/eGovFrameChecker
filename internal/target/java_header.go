package target

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

const (
	javaEOF        rune = -1
	javaIdentifier rune = -2
	javaLiteral    rune = -3
)

type javaHeader struct {
	source         *bufio.Reader
	pending        []rune
	err            error
	backslashes    int
	previousEscape bool
	name           string
}

func (h *javaHeader) packageName() string {
	if h.peek(0) == '\uFEFF' {
		h.take()
	}
	token := h.token()
	for token == '@' {
		for {
			if h.token() != javaIdentifier {
				return ""
			}
			token = h.token()
			if token != '.' {
				break
			}
		}
		if token == '(' {
			for depth := 1; depth > 0; {
				switch h.token() {
				case '(':
					depth++
				case ')':
					depth--
				case javaEOF:
					return ""
				}
			}
			token = h.token()
		}
	}
	if token != javaIdentifier || h.name != "package" {
		return ""
	}

	var parts []string
	for h.token() == javaIdentifier {
		parts = append(parts, h.name)
		switch h.token() {
		case ';':
			return strings.Join(parts, ".")
		case '.':
			continue
		default:
			return ""
		}
	}
	return ""
}

func (h *javaHeader) token() rune {
	for {
		switch r := h.peek(0); r {
		case ' ', '\t', '\f', '\r', '\n':
			h.take()
		case '/':
			switch h.peek(1) {
			case '/':
				for r := h.take(); r != javaEOF && r != '\r' && r != '\n'; r = h.take() {
				}
			case '*':
				h.take()
				h.take()
				for h.peek(0) != javaEOF {
					if h.take() == '*' && h.peek(0) == '/' {
						h.take()
						break
					}
				}
			default:
				return h.take()
			}
		default:
			if r == '"' || r == '\'' {
				h.skipLiteral()
				return javaLiteral
			}
			if r, _ := h.identifierRune(); javaIdentifierStart(r) {
				h.readIdentifier()
				return javaIdentifier
			}
			return h.take()
		}
	}
}

func (h *javaHeader) skipLiteral() {
	quote := h.take()
	textBlock := quote == '"' && h.peek(0) == '"' && h.peek(1) == '"'
	if textBlock {
		h.take()
		h.take()
	}
	for {
		switch r := h.take(); {
		case r == javaEOF:
			return
		case r == '\\':
			h.take()
		case r == quote:
			if !textBlock {
				return
			}
			if h.peek(0) == '"' && h.peek(1) == '"' {
				h.take()
				h.take()
				return
			}
		}
	}
}

func javaIdentifierStart(r rune) bool {
	return unicode.IsLetter(r) || unicode.In(r, unicode.Nl, unicode.Sc, unicode.Pc)
}

func (h *javaHeader) identifierRune() (rune, int) {
	r := h.peek(0)
	if 0xD800 <= r && r <= 0xDBFF {
		if next := h.peek(1); 0xDC00 <= next && next <= 0xDFFF {
			return utf16.DecodeRune(r, next), 2
		}
	}
	return r, 1
}

func (h *javaHeader) readIdentifier() {
	var name strings.Builder
	for {
		r, width := h.identifierRune()
		ignorable := unicode.Is(unicode.Cf, r) || (0 <= r && r <= 8) ||
			(0x0E <= r && r <= 0x1B) || (0x7F <= r && r <= 0x9F)
		if !javaIdentifierStart(r) && !unicode.In(r, unicode.Nd, unicode.Mn, unicode.Mc) && !ignorable {
			break
		}
		if !ignorable {
			name.WriteRune(r)
		}
		for range width {
			h.take()
		}
	}
	h.name = name.String()
}

func (h *javaHeader) peek(offset int) rune {
	for len(h.pending) <= offset && h.err == nil {
		r, err := h.readRune()
		if err != nil {
			h.err = err
			break
		}
		h.pending = append(h.pending, r)
	}
	if offset >= len(h.pending) {
		return javaEOF
	}
	return h.pending[offset]
}

func (h *javaHeader) take() rune {
	r := h.peek(0)
	if r != javaEOF {
		copy(h.pending, h.pending[1:])
		h.pending = h.pending[:len(h.pending)-1]
	}
	return r
}

// Java translates eligible Unicode escapes before recognizing comments or literals.
func (h *javaHeader) readRune() (rune, error) {
	r, _, err := h.source.ReadRune()
	if err != nil {
		return 0, err
	}
	escaped := false
	if r == '\\' && (h.previousEscape || h.backslashes%2 == 0) {
		next, err := h.source.Peek(1)
		if err != nil && err != io.EOF {
			return 0, err
		}
		if err == nil && next[0] == 'u' {
			for err == nil && next[0] == 'u' {
				h.source.Discard(1)
				next, err = h.source.Peek(1)
			}
			if err != nil && err != io.EOF {
				return 0, err
			}
			digits, err := h.source.Peek(4)
			if err != nil && err != io.EOF {
				return 0, err
			}
			if err == nil {
				if value, parseErr := strconv.ParseUint(string(digits), 16, 16); parseErr == nil {
					h.source.Discard(4)
					r, escaped = rune(value), true
				}
			}
		}
	}
	h.previousEscape = escaped
	if r == '\\' {
		h.backslashes++
	} else {
		h.backslashes = 0
	}
	return r, nil
}
