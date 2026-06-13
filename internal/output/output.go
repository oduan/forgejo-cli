package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func WriteBody(w io.Writer, body []byte) error {
	if w == nil {
		return errors.New("output writer is nil")
	}

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}

	out := body
	if trimmed[0] == '{' || trimmed[0] == '[' {
		var indented bytes.Buffer
		if err := json.Indent(&indented, trimmed, "", "  "); err == nil {
			out = indented.Bytes()
		}
	}

	return writeWithTrailingNewline(w, out)
}

func WriteBodyWithFields(w io.Writer, body []byte, fields []string) error {
	if len(fields) == 0 {
		return WriteBody(w, body)
	}
	if w == nil {
		return errors.New("output writer is nil")
	}

	filtered, err := filterFields(bytes.TrimSpace(body), fields)
	if err != nil {
		return err
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, filtered, "", "  "); err != nil {
		return err
	}
	return writeWithTrailingNewline(w, indented.Bytes())
}

func filterFields(body []byte, fields []string) ([]byte, error) {
	if len(body) == 0 {
		return nil, fmt.Errorf("cannot filter fields from empty response body")
	}
	switch body[0] {
	case '{':
		var object map[string]json.RawMessage
		if err := json.Unmarshal(body, &object); err != nil {
			return nil, err
		}
		return filterObject(object, fields), nil
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(body, &items); err != nil {
			return nil, err
		}
		var out bytes.Buffer
		out.WriteByte('[')
		for i, item := range items {
			var object map[string]json.RawMessage
			if err := json.Unmarshal(item, &object); err != nil {
				return nil, fmt.Errorf("--fields requires an array of objects")
			}
			if i > 0 {
				out.WriteByte(',')
			}
			out.Write(filterObject(object, fields))
		}
		out.WriteByte(']')
		return out.Bytes(), nil
	default:
		return nil, fmt.Errorf("--fields requires a JSON object or array of objects")
	}
}

func filterObject(object map[string]json.RawMessage, fields []string) []byte {
	var out bytes.Buffer
	out.WriteByte('{')
	written := 0
	for _, field := range fields {
		value, ok := object[field]
		if !ok {
			continue
		}
		if written > 0 {
			out.WriteByte(',')
		}
		name, _ := json.Marshal(field)
		out.Write(name)
		out.WriteByte(':')
		out.Write(value)
		written++
	}
	out.WriteByte('}')
	return out.Bytes()
}

func writeWithTrailingNewline(w io.Writer, out []byte) error {
	if len(out) == 0 {
		return nil
	}
	if _, err := w.Write(out); err != nil {
		return err
	}
	if out[len(out)-1] != '\n' {
		_, err := w.Write([]byte("\n"))
		return err
	}
	return nil
}
