// Package legacyutil contains bounded, source-characterized shared utilities.
// No financial or credential behavior is activated by these helpers.
package legacyutil

import (
	"errors"
	"iter"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrRange     = errors.New("invalid or oversized legacy range")
	ErrIndex     = errors.New("legacy range index out of bounds")
	rangePattern = regexp.MustCompile(`\{([nl]?)([0-9]+)-([0-9]+)\}`)
)

const maxRangeValues = 1 << 20
const maxPatternBytes = 4096

type segment struct {
	literal string
	start   uint64
	count   uint64
	width   int
}

// RangeString represents a Cartesian product in legacy iteration order,
// using bounded lazy indexing instead of allocating all generated strings.
type RangeString struct {
	parts []segment
	count uint64
}

func ParseRangeString(pattern string, pad bool) (RangeString, error) {
	if len(pattern) > maxPatternBytes {
		return RangeString{}, ErrRange
	}
	r := RangeString{count: 1}
	last := 0
	for _, m := range rangePattern.FindAllStringSubmatchIndex(pattern, -1) {
		if m[0] > last {
			r.parts = append(r.parts, segment{literal: pattern[last:m[0]], count: 1})
		}
		start, err1 := strconv.ParseUint(pattern[m[4]:m[5]], 10, 63)
		end, err2 := strconv.ParseUint(pattern[m[6]:m[7]], 10, 63)
		if err1 != nil || err2 != nil || end <= start {
			return RangeString{}, ErrRange
		}
		count := end - start + 1
		if count > maxRangeValues/r.count {
			return RangeString{}, ErrRange
		}
		width := 0
		flag := pattern[m[2]:m[3]]
		if flag == "l" || (flag != "n" && pad) {
			width = len(strconv.FormatUint(end, 10))
		}
		r.parts = append(r.parts, segment{start: start, count: count, width: width})
		r.count *= count
		last = m[1]
	}
	if last < len(pattern) {
		r.parts = append(r.parts, segment{literal: pattern[last:], count: 1})
	}
	return r, nil
}

func (r RangeString) Len() int { return int(r.count) }

// At retains Python list negative-index behavior for RangeString.
func (r RangeString) At(index int) (string, error) {
	n := r.Len()
	if index < 0 {
		index += n
	}
	if index < 0 || index >= n {
		return "", ErrIndex
	}
	chunks := make([]string, len(r.parts))
	i := uint64(index)
	for pos := len(r.parts) - 1; pos >= 0; pos-- {
		p := r.parts[pos]
		if p.count == 1 {
			chunks[pos] = p.literal
			continue
		}
		v := strconv.FormatUint(p.start+i%p.count, 10)
		i /= p.count
		if len(v) < p.width {
			v = strings.Repeat("0", p.width-len(v)) + v
		}
		chunks[pos] = v
	}
	return strings.Join(chunks, ""), nil
}

// MultiString concatenates comma-delimited range strings. As in IBSng,
// a too-high index returns the last value and a negative index is rejected.
type MultiString struct {
	parts []RangeString
	count int
}

func ParseMultiString(pattern string, pad bool) (MultiString, error) {
	if len(pattern) > maxPatternBytes {
		return MultiString{}, ErrRange
	}
	var m MultiString
	for _, p := range strings.Split(pattern, ",") {
		r, err := ParseRangeString(p, pad)
		if err != nil || r.Len() > maxRangeValues-m.count {
			return MultiString{}, ErrRange
		}
		m.parts = append(m.parts, r)
		m.count += r.Len()
	}
	return m, nil
}
func (m MultiString) Len() int { return m.count }
func (m MultiString) At(index int) (string, error) {
	if index < 0 || m.count == 0 {
		return "", ErrIndex
	}
	if index >= m.count {
		index = m.count - 1
	}
	for _, r := range m.parts {
		if index < r.Len() {
			return r.At(index)
		}
		index -= r.Len()
	}
	return "", ErrIndex
}

// Slice returns a lazy view of the half-open selection used by legacy
// MultiStr. Unlike At, a selection beyond the end is empty.
func (m MultiString) Slice(start, end int) (iter.Seq[string], error) {
	if start < 0 || end < 0 {
		return nil, ErrIndex
	}
	end = min(end, m.count)
	return func(yield func(string) bool) {
		offset := 0
		for _, part := range m.parts {
			if offset >= end || start >= end {
				return
			}
			for i := max(start-offset, 0); i < min(end-offset, part.Len()); i++ {
				value, _ := part.At(i)
				if !yield(value) {
					return
				}
			}
			offset += part.Len()
		}
	}, nil
}
