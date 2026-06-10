package execute

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/oduan/forgejo-cli/internal/registry"
)

// BuildURL constructs a Forgejo API request URL from a base URL, API path, operation, path arguments, and query values.
func BuildURL(baseURL, apiBasePath string, op registry.Operation, pathArgs []string, query url.Values) (string, error) {
	if baseURL == "" {
		return "", fmt.Errorf("base URL is required")
	}
	parsedBase, err := url.Parse(baseURL)
	if err != nil || parsedBase.Scheme == "" || parsedBase.Host == "" {
		return "", fmt.Errorf("invalid base URL %q", baseURL)
	}
	if len(pathArgs) > len(op.PathParams) {
		return "", fmt.Errorf("extra path arg %q", pathArgs[len(op.PathParams)])
	}

	operationPath := op.Path
	for i, name := range op.PathParams {
		if i >= len(pathArgs) {
			return "", fmt.Errorf("missing path parameter %q", name)
		}
		operationPath = strings.ReplaceAll(operationPath, "{"+name+"}", url.PathEscape(pathArgs[i]))
	}

	built := strings.TrimRight(baseURL, "/") + joinURLPaths(apiBasePath, operationPath)
	if len(query) > 0 {
		built += "?" + query.Encode()
	}
	return built, nil
}

func joinURLPaths(parts ...string) string {
	var joined []string
	for _, part := range parts {
		part = strings.Trim(part, "/")
		if part == "" {
			continue
		}
		joined = append(joined, part)
	}
	if len(joined) == 0 {
		return ""
	}
	return "/" + strings.Join(joined, "/")
}
