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

func TestWriteBodyWithFieldsFiltersObjectInRequestedOrder(t *testing.T) {
	var buf bytes.Buffer

	err := WriteBodyWithFields(&buf, []byte(`{"number":7,"title":"Bug","body":"long text","state":"open"}`), []string{"title", "number"})
	if err != nil {
		t.Fatalf("WriteBodyWithFields() error = %v", err)
	}

	want := "{\n  \"title\": \"Bug\",\n  \"number\": 7\n}\n"
	if got := buf.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteBodyWithFieldsFiltersArrayObjectsInRequestedOrder(t *testing.T) {
	var buf bytes.Buffer

	err := WriteBodyWithFields(&buf, []byte(`[{"number":1,"title":"One","body":"A"},{"number":2,"title":"Two","body":"B"}]`), []string{"title"})
	if err != nil {
		t.Fatalf("WriteBodyWithFields() error = %v", err)
	}

	want := "[\n  {\n    \"title\": \"One\"\n  },\n  {\n    \"title\": \"Two\"\n  }\n]\n"
	if got := buf.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteBodyWithFieldsRejectsUnsupportedBodies(t *testing.T) {
	cases := []struct {
		name string
		body []byte
	}{
		{name: "plain text", body: []byte("plain")},
		{name: "number", body: []byte("123")},
		{name: "array of strings", body: []byte(`["a"]`)},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := WriteBodyWithFields(&buf, tt.body, []string{"title"})
			if err == nil {
				t.Fatal("WriteBodyWithFields() error = nil, want error")
			}
			if buf.Len() != 0 {
				t.Fatalf("output = %q, want empty on error", buf.String())
			}
		})
	}
}
