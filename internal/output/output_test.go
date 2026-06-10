package output

import (
	"bytes"
	"testing"
)

func TestWriteBodyPrintsCompactJSONObjectAsIndentedJSONWithTrailingNewline(t *testing.T) {
	var buf bytes.Buffer

	err := WriteBody(&buf, []byte(`{"name":"repo","private":true}`))
	if err != nil {
		t.Fatalf("WriteBody() error = %v", err)
	}

	want := "{\n  \"name\": \"repo\",\n  \"private\": true\n}\n"
	if got := buf.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteBodyPrintsCompactJSONArrayAsIndentedJSONWithTrailingNewline(t *testing.T) {
	var buf bytes.Buffer

	err := WriteBody(&buf, []byte(`[{"id":1},{"id":2}]`))
	if err != nil {
		t.Fatalf("WriteBody() error = %v", err)
	}

	want := "[\n  {\n    \"id\": 1\n  },\n  {\n    \"id\": 2\n  }\n]\n"
	if got := buf.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteBodyPrintsNonJSONUnchangedAndAddsTrailingNewlineWhenNeeded(t *testing.T) {
	var buf bytes.Buffer

	err := WriteBody(&buf, []byte("plain text"))
	if err != nil {
		t.Fatalf("WriteBody() error = %v", err)
	}

	want := "plain text\n"
	if got := buf.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteBodyPrintsNonJSONUnchangedWhenTrailingNewlineExists(t *testing.T) {
	var buf bytes.Buffer

	err := WriteBody(&buf, []byte("plain text\n"))
	if err != nil {
		t.Fatalf("WriteBody() error = %v", err)
	}

	want := "plain text\n"
	if got := buf.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteBodyPrintsNothingForEmptyOrWhitespaceOnlyBody(t *testing.T) {
	for _, body := range [][]byte{nil, []byte(""), []byte(" \n\t ")} {
		var buf bytes.Buffer

		err := WriteBody(&buf, body)
		if err != nil {
			t.Fatalf("WriteBody() error = %v", err)
		}
		if got := buf.String(); got != "" {
			t.Fatalf("output = %q, want empty", got)
		}
	}
}

func TestWriteBodyWithNilWriterReturnsError(t *testing.T) {
	err := WriteBody(nil, []byte(`{"ok":true}`))
	if err == nil {
		t.Fatal("WriteBody() error = nil, want error")
	}
}
