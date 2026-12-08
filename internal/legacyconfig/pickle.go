package legacyconfig

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"
)

// StoredRow contains a defs-table value after database transport decoding.
// Never log Value; this is not a raw SQL literal.
type StoredRow struct {
	Key   string
	Value string
}

// DecodeStoredRows accepts the bounded primitive subset of Python 2
// pickle protocol 0 used by IBSng. No general unpickling or code execution.
// Unknown formats and secrets require separate explicit migration review.
func DecodeStoredRows(rows []StoredRow, defaults bool) (Snapshot, error) {
	defs := map[string]Definition{}
	for _, d := range Catalog() {
		defs[d.Key] = d
	}
	if len(rows) > len(defs) {
		return Snapshot{}, ErrInvalid
	}
	values := map[string]json.RawMessage{}
	total := 0
	for _, row := range rows {
		d, ok := defs[row.Key]
		if !ok || d.RequiresExplicitSecret || len(row.Value) > 16<<10 || len(row.Value) > 64<<10-total {
			return Snapshot{}, ErrInvalid
		}
		if _, dup := values[row.Key]; dup {
			return Snapshot{}, ErrInvalid
		}
		total += len(row.Value)
		v, err := decodePrimitive(row.Value)
		if err != nil {
			return Snapshot{}, ErrInvalid
		}
		// Old boolean and integer toggles were interchangeable.
		if d.Kind == "boolean" {
			if n, ok := v.(int64); ok && n >= 0 && n <= 1 {
				v = n == 1
			}
		} else if d.Kind == "flag" {
			if b, ok := v.(bool); ok {
				if b {
					v = int64(1)
				} else {
					v = int64(0)
				}
			}
		}
		// Memo references can repeat a long string without repeating its
		// serialized bytes. Validate lists before expanding them into JSON.
		if addresses, ok := v.([]string); ok && (d.Kind != "ips" || !validIPList(addresses)) {
			return Snapshot{}, ErrInvalid
		}
		raw, err := json.Marshal(v)
		if err != nil || !valid(d.Kind, raw) {
			return Snapshot{}, ErrInvalid
		}
		values[row.Key] = raw
	}
	normalized, err := json.Marshal(values)
	if err != nil {
		return Snapshot{}, ErrInvalid
	}
	return Decode(normalized, defaults)
}

type primitiveParser struct {
	data string
	pos  int
	memo map[int]any
}

func (p *primitiveParser) line() (string, error) {
	i := strings.IndexByte(p.data[p.pos:], '\n')
	if i < 0 {
		return "", ErrInvalid
	}
	s := p.data[p.pos : p.pos+i]
	p.pos += i + 1
	return s, nil
}

func (p *primitiveParser) take(c byte) bool {
	if p.pos >= len(p.data) || p.data[p.pos] != c {
		return false
	}
	p.pos++
	return true
}

func (p *primitiveParser) memoID() (int, error) {
	s, err := p.line()
	if err != nil || len(s) == 0 || len(s) > 4 {
		return 0, ErrInvalid
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, ErrInvalid
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n > 1024 {
		return 0, ErrInvalid
	}
	return n, nil
}

func (p *primitiveParser) remember(v any) error {
	for p.take('p') {
		n, err := p.memoID()
		if err != nil {
			return ErrInvalid
		}
		if _, ok := p.memo[n]; ok {
			return ErrInvalid
		}
		p.memo[n] = v
	}
	return nil
}

// Strict grammar: scalar [PUT]* STOP or MARK LIST [PUT]*
// (string [PUT]* APPEND)* STOP. GET may reference only a memoized string.
func decodePrimitive(data string) (any, error) {
	if len(data) == 0 || len(data) > 16<<10 {
		return nil, ErrInvalid
	}
	p := primitiveParser{data: data, memo: map[int]any{}}
	var value any
	if p.take('(') {
		if !p.take('l') || p.remember(nil) != nil {
			return nil, ErrInvalid
		}
		list := []string{}
		for p.pos < len(data) && data[p.pos] != '.' {
			if len(list) >= 256 {
				return nil, ErrInvalid
			}
			v, err := p.scalar(true)
			s, ok := v.(string)
			if err != nil || !ok || !p.take('a') {
				return nil, ErrInvalid
			}
			list = append(list, s)
		}
		value = list
	} else {
		v, err := p.scalar(false)
		if err != nil {
			return nil, ErrInvalid
		}
		value = v
	}
	if !p.take('.') || p.pos != len(data) {
		return nil, ErrInvalid
	}
	return value, nil
}

func (p *primitiveParser) scalar(allowGet bool) (any, error) {
	if p.pos >= len(p.data) {
		return nil, ErrInvalid
	}
	op := p.data[p.pos]
	p.pos++
	var value any
	switch op {
	case 'I', 'L':
		s, err := p.line()
		if err != nil {
			return nil, ErrInvalid
		}
		if op == 'I' && (s == "00" || s == "01") {
			value = s == "01"
			break
		}
		if op == 'L' {
			if !strings.HasSuffix(s, "L") {
				return nil, ErrInvalid
			}
			s = strings.TrimSuffix(s, "L")
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, ErrInvalid
		}
		value = n
	case 'S':
		s, err := p.line()
		if err != nil {
			return nil, ErrInvalid
		}
		value, err = pythonString(s)
		if err != nil {
			return nil, ErrInvalid
		}
	case 'g':
		if !allowGet {
			return nil, ErrInvalid
		}
		id, err := p.memoID()
		if err != nil {
			return nil, ErrInvalid
		}
		s, ok := p.memo[id].(string)
		if !ok {
			return nil, ErrInvalid
		}
		value = s
	default:
		return nil, ErrInvalid
	}
	if err := p.remember(value); err != nil {
		return nil, err
	}
	return value, nil
}

// Decode the quoted Python 2 byte-string representation without evaluating
// it. Invalid UTF-8 needs explicit encoding review, never replacement.
func pythonString(s string) (string, error) {
	if len(s) < 2 || len(s) > 16<<10 {
		return "", ErrInvalid
	}
	q := s[0]
	if (q != '\'' && q != '"') || s[len(s)-1] != q {
		return "", ErrInvalid
	}
	var out strings.Builder
	for i := 1; i < len(s)-1; i++ {
		c := s[i]
		if c == q || c < 32 || c >= 127 {
			return "", ErrInvalid
		}
		if c != '\\' {
			out.WriteByte(c)
			continue
		}
		i++
		if i >= len(s)-1 {
			return "", ErrInvalid
		}
		switch s[i] {
		case '\\', '\'', '"':
			out.WriteByte(s[i])
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'x':
			if i+2 >= len(s)-1 {
				return "", ErrInvalid
			}
			v, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err != nil {
				return "", ErrInvalid
			}
			out.WriteByte(byte(v))
			i += 2
		default:
			if s[i] < '0' || s[i] > '7' {
				return "", ErrInvalid
			}
			j := i + 1
			for j < len(s)-1 && j < i+3 && s[j] >= '0' && s[j] <= '7' {
				j++
			}
			v, err := strconv.ParseUint(s[i:j], 8, 8)
			if err != nil {
				return "", ErrInvalid
			}
			out.WriteByte(byte(v))
			i = j - 1
		}
	}
	v := out.String()
	if len(v) > 4096 || !utf8.ValidString(v) {
		return "", ErrInvalid
	}
	return v, nil
}
