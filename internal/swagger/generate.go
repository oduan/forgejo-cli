package swagger

import (
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/oduan/forgejo-cli/internal/registry"
)

var SelectedTags = map[string]bool{
	"notification": true,
	"organization": true,
	"package":      true,
	"issue":        true,
	"repository":   true,
	"user":         true,
}

type GeneratedRegistry struct {
	APIBasePath string
	Operations  []registry.Operation
	Aliases     map[string]string
}

func Generate(r io.Reader) (GeneratedRegistry, error) {
	var doc Swagger
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return GeneratedRegistry{}, err
	}

	generated := GeneratedRegistry{
		APIBasePath: doc.BasePath,
		Aliases: map[string]string{
			"org":  "organization",
			"repo": "repository",
		},
	}

	for path, item := range doc.Paths {
		for _, methodOp := range operationsForPath(path, item) {
			resource, ok := selectedResource(methodOp.op.Tags)
			if !ok {
				continue
			}

			op := registry.Operation{
				Resource:    resource,
				Action:      actionForOperation(resource, methodOp.op.OperationID),
				Method:      methodOp.method,
				Path:        path,
				OperationID: methodOp.op.OperationID,
			}
			for _, param := range methodOp.op.Parameters {
				switch param.In {
				case "path":
					op.PathParams = append(op.PathParams, param.Name)
				case "query":
					op.QueryParams = append(op.QueryParams, param.Name)
				case "body":
					op.HasBody = true
				}
			}
			op.ResponseFields = responseFields(methodOp.op.Responses, doc.Responses, doc.Definitions)
			generated.Operations = append(generated.Operations, op)
		}
	}

	sort.Slice(generated.Operations, func(i, j int) bool {
		a, b := generated.Operations[i], generated.Operations[j]
		if a.Resource != b.Resource {
			return a.Resource < b.Resource
		}
		if a.Action != b.Action {
			return a.Action < b.Action
		}
		if a.Method != b.Method {
			return a.Method < b.Method
		}
		return a.Path < b.Path
	})

	seen := make(map[string]registry.Operation, len(generated.Operations))
	for _, op := range generated.Operations {
		key := op.Resource + "\x00" + op.Action
		if existing, ok := seen[key]; ok {
			return GeneratedRegistry{}, fmt.Errorf("duplicate operation for %s/%s: %s and %s", op.Resource, op.Action, existing.OperationID, op.OperationID)
		}
		seen[key] = op
	}

	return generated, nil
}

func RenderGo(w io.Writer, generated GeneratedRegistry) error {
	var b strings.Builder
	b.WriteString("package registry\n\n")
	fmt.Fprintf(&b, "const GeneratedAPIBasePath = %q\n\n", generated.APIBasePath)
	b.WriteString("var GeneratedOperations = []Operation{\n")
	for _, op := range generated.Operations {
		fmt.Fprintf(&b, "{Resource: %q, Action: %q, Method: %q, Path: %q, OperationID: %q", op.Resource, op.Action, op.Method, op.Path, op.OperationID)
		if len(op.PathParams) > 0 {
			fmt.Fprintf(&b, ", PathParams: []string{%s}", quotedStrings(op.PathParams))
		}
		if len(op.QueryParams) > 0 {
			fmt.Fprintf(&b, ", QueryParams: []string{%s}", quotedStrings(op.QueryParams))
		}
		if len(op.ResponseFields) > 0 {
			fmt.Fprintf(&b, ", ResponseFields: []string{%s}", quotedStrings(op.ResponseFields))
		}
		if op.HasBody {
			b.WriteString(", HasBody: true")
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	b.WriteString("var GeneratedAliases = map[string]string{\n")
	aliases := make([]string, 0, len(generated.Aliases))
	for alias := range generated.Aliases {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	for _, alias := range aliases {
		fmt.Fprintf(&b, "%q: %q,\n", alias, generated.Aliases[alias])
	}
	b.WriteString("}\n\n")
	b.WriteString("func Generated() (Registry, error) { return New(GeneratedOperations, GeneratedAliases) }\n")

	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return err
	}
	_, err = w.Write(formatted)
	return err
}

type pathOperation struct {
	method string
	op     *Operation
}

func operationsForPath(_ string, item PathItem) []pathOperation {
	candidates := []pathOperation{
		{method: "GET", op: item.Get},
		{method: "POST", op: item.Post},
		{method: "PUT", op: item.Put},
		{method: "PATCH", op: item.Patch},
		{method: "DELETE", op: item.Delete},
	}
	out := candidates[:0]
	for _, candidate := range candidates {
		if candidate.op != nil {
			out = append(out, candidate)
		}
	}
	return out
}

func selectedResource(tags []string) (string, bool) {
	for _, tag := range tags {
		if SelectedTags[tag] {
			return tag, true
		}
	}
	return "", false
}

func responseFields(operationResponses map[string]Response, globalResponses map[string]Response, definitions map[string]Schema) []string {
	if len(operationResponses) == 0 {
		return nil
	}
	codes := make([]string, 0, len(operationResponses))
	for code := range operationResponses {
		if strings.HasPrefix(code, "2") {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	for _, code := range codes {
		fields := responseSchemaFields(operationResponses[code], globalResponses, definitions)
		if len(fields) > 0 {
			return fields
		}
	}
	return nil
}

func responseSchemaFields(response Response, globalResponses map[string]Response, definitions map[string]Schema) []string {
	if response.Ref != "" {
		name := strings.TrimPrefix(response.Ref, "#/responses/")
		global, ok := globalResponses[name]
		if !ok {
			return nil
		}
		return responseSchemaFields(global, globalResponses, definitions)
	}
	return schemaFields(response.Schema, definitions)
}

func schemaFields(schema *Schema, definitions map[string]Schema) []string {
	if schema == nil {
		return nil
	}
	if schema.Ref != "" {
		name := strings.TrimPrefix(schema.Ref, "#/definitions/")
		definition, ok := definitions[name]
		if !ok {
			return nil
		}
		return schemaFields(&definition, definitions)
	}
	if schema.Type == "array" && schema.Items != nil {
		return schemaFields(schema.Items, definitions)
	}
	seen := make(map[string]bool)
	for _, part := range schema.AllOf {
		for _, field := range schemaFields(&part, definitions) {
			seen[field] = true
		}
	}
	for field := range schema.Properties {
		seen[field] = true
	}
	if len(seen) == 0 {
		return nil
	}
	fields := make([]string, 0, len(seen))
	for field := range seen {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

var manualActions = map[string]string{
	"userGetCurrent":    "current",
	"repoGet":           "get",
	"repoSearch":        "search",
	"issueListIssues":   "list",
	"issueCreateIssue":  "create",
	"issueSearchIssues": "search",
	"orgGetAll":         "list",
	"orgGet":            "get",
	"notifyGetList":     "list",
	"notifyReadList":    "read-list",
	"listPackages":      "list",
	"getPackage":        "get",
}

func actionForOperation(resource, operationID string) string {
	if action, ok := manualActions[operationID]; ok {
		return action
	}

	name := operationID
	for _, prefix := range prefixesForResource(resource) {
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
			name = name[len(prefix):]
			break
		}
	}
	return wordsToKebab(splitWords(name))
}

func prefixesForResource(resource string) []string {
	switch resource {
	case "repository":
		return []string{"repository", "repo"}
	case "organization":
		return []string{"organization", "org"}
	case "notification":
		return []string{"notification", "notify"}
	case "package":
		return []string{"package", "packages"}
	default:
		return []string{resource}
	}
}

var nonAlphaNum = regexp.MustCompile(`[^A-Za-z0-9]+`)

func splitWords(s string) []string {
	s = nonAlphaNum.ReplaceAllString(s, " ")
	var words []string
	for _, part := range strings.Fields(s) {
		var current []rune
		for i, r := range part {
			if i > 0 && unicode.IsUpper(r) && len(current) > 0 {
				words = append(words, string(current))
				current = nil
			}
			current = append(current, r)
		}
		if len(current) > 0 {
			words = append(words, string(current))
		}
	}
	return words
}

func wordsToKebab(words []string) string {
	for i := range words {
		words[i] = strings.ToLower(words[i])
	}
	return strings.Join(words, "-")
}

func quotedStrings(values []string) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = fmt.Sprintf("%q", value)
	}
	return strings.Join(parts, ", ")
}
