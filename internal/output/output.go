package output

import (
	"bytes"
	"encoding/json"
	"errors"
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

	if _, err := w.Write(out); err != nil {
		return err
	}
	if out[len(out)-1] != '\n' {
		_, err := w.Write([]byte("\n"))
		return err
	}
	return nil
}
