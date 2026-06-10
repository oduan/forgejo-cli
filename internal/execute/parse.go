package execute

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

// Invocation contains parsed resource invocation arguments.
type Invocation struct {
	PathArgs []string
	Query    url.Values
	Body     []byte
	BodySet  bool
}

// ParseInvocation parses path arguments, repeated query parameters, and request body input.
func ParseInvocation(args []string, stdin io.Reader) (Invocation, error) {
	inv := Invocation{Query: url.Values{}}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--query":
			value, ok := nextFlagValue(args, &i)
			if !ok {
				return Invocation{}, fmt.Errorf("missing value for --query")
			}
			key, val, ok := strings.Cut(value, "=")
			if !ok || key == "" {
				return Invocation{}, fmt.Errorf("invalid query %q: want key=value", value)
			}
			inv.Query.Add(key, val)
		case "--body-json":
			if inv.BodySet {
				return Invocation{}, fmt.Errorf("cannot use both --body and --body-json")
			}
			value, ok := nextFlagValue(args, &i)
			if !ok {
				return Invocation{}, fmt.Errorf("missing value for --body-json")
			}
			inv.Body = []byte(value)
			inv.BodySet = true
		case "--body":
			if inv.BodySet {
				return Invocation{}, fmt.Errorf("cannot use both --body and --body-json")
			}
			value, ok := nextFlagValue(args, &i)
			if !ok {
				return Invocation{}, fmt.Errorf("missing value for --body")
			}
			body, err := readBody(value, stdin)
			if err != nil {
				return Invocation{}, err
			}
			inv.Body = body
			inv.BodySet = true
		default:
			if strings.HasPrefix(arg, "--") {
				return Invocation{}, fmt.Errorf("unknown flag: %s", arg)
			}
			inv.PathArgs = append(inv.PathArgs, arg)
		}
	}

	return inv, nil
}

func nextFlagValue(args []string, index *int) (string, bool) {
	if *index+1 >= len(args) {
		return "", false
	}
	value := args[*index+1]
	if strings.HasPrefix(value, "--") {
		return "", false
	}
	*index = *index + 1
	return value, true
}

func readBody(value string, stdin io.Reader) ([]byte, error) {
	if value == "-" {
		if stdin == nil {
			return nil, fmt.Errorf("stdin is required for --body -")
		}
		return io.ReadAll(stdin)
	}
	path := strings.TrimPrefix(value, "@")
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read body %q: %w", path, err)
	}
	return body, nil
}
