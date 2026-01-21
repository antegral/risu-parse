package common

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ExtractPath extracts a value from a nested map using dot-notation path.
// Supports: "data.name", "data.items[0].value", "data[0][1]"
func ExtractPath(data map[string]interface{}, path string) (interface{}, error) {
	if path == "" {
		return nil, fmt.Errorf("empty path")
	}

	segments := ParsePath(path)
	if len(segments) == 0 {
		return nil, fmt.Errorf("invalid path: %s", path)
	}

	var current interface{} = data

	for i, segment := range segments {
		switch v := current.(type) {
		case map[string]interface{}:
			val, ok := v[segment]
			if !ok {
				return nil, fmt.Errorf("path not found: %s (key '%s' not found)", path, segment)
			}
			current = val

		case []interface{}:
			idx, err := strconv.Atoi(segment)
			if err != nil {
				return nil, fmt.Errorf("path not found: %s (expected array index, got '%s')", path, segment)
			}
			if idx < 0 || idx >= len(v) {
				return nil, fmt.Errorf("path not found: %s (index %d out of range, array length %d)", path, idx, len(v))
			}
			current = v[idx]

		default:
			remainingPath := strings.Join(segments[i:], ".")
			return nil, fmt.Errorf("path not found: %s (cannot traverse into %T at '%s')", path, current, remainingPath)
		}
	}

	return current, nil
}

// ParsePath splits a path into segments.
// "data.items[0].name" → ["data", "items", "0", "name"]
// "data[0][1]" → ["data", "0", "1"]
func ParsePath(path string) []string {
	var segments []string
	var current strings.Builder

	for i := 0; i < len(path); i++ {
		ch := rune(path[i])

		switch ch {
		case '.':
			if current.Len() > 0 {
				segments = append(segments, current.String())
				current.Reset()
			}

		case '[':
			if current.Len() > 0 {
				segments = append(segments, current.String())
				current.Reset()
			}
			// Parse index until ]
			i++
			for i < len(path) && path[i] != ']' {
				current.WriteByte(path[i])
				i++
			}
			if current.Len() > 0 {
				segments = append(segments, current.String())
				current.Reset()
			}

		case ']':
			// Skip, already handled

		default:
			current.WriteRune(ch)
		}
	}

	if current.Len() > 0 {
		segments = append(segments, current.String())
	}

	return segments
}

// FormatValue converts a value to string for stdout output.
// - string: raw value (no quotes)
// - number/bool: raw value
// - map/slice: JSON
// - []byte: "[binary data: N bytes]"
// - nil: "null"
func FormatValue(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return "null"

	case string:
		return v

	case bool:
		if v {
			return "true"
		}
		return "false"

	case float64:
		// Format without unnecessary decimal places
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)

	case int, int64, int32:
		return fmt.Sprintf("%d", v)

	case []byte:
		return fmt.Sprintf("[binary data: %d bytes]", len(v))

	case TimestampValue:
		// For timestamp values, show the formatted time
		return v.Formatted

	case map[string]interface{}, []interface{}:
		// Output as JSON for complex types
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("[error marshaling: %v]", err)
		}
		return string(b)

	default:
		// Try JSON for unknown types
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(b)
	}
}

