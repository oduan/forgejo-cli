package registry

import (
	"fmt"
	"sort"
)

type Operation struct {
	Resource       string
	Action         string
	Method         string
	Path           string
	OperationID    string
	PathParams     []string
	QueryParams    []string
	ResponseFields []string
	HasBody        bool
}

type Registry struct {
	operations []Operation
	byKey      map[string]Operation
	aliases    map[string]string
}

func New(ops []Operation, aliases map[string]string) (Registry, error) {
	r := Registry{
		operations: make([]Operation, len(ops)),
		byKey:      make(map[string]Operation, len(ops)),
		aliases:    make(map[string]string, len(aliases)),
	}

	for i, op := range ops {
		r.operations[i] = cloneOperation(op)
	}
	for alias, canonical := range aliases {
		r.aliases[alias] = canonical
	}
	for alias, canonical := range r.aliases {
		if _, ok := r.aliases[canonical]; ok {
			return Registry{}, fmt.Errorf("alias %q points to alias %q", alias, canonical)
		}
	}

	for _, op := range r.operations {
		canonical := r.CanonicalResource(op.Resource)
		key := registryKey(canonical, op.Action)
		if existing, ok := r.byKey[key]; ok {
			return Registry{}, fmt.Errorf("duplicate operation for %s/%s: %s and %s", canonical, op.Action, existing.OperationID, op.OperationID)
		}
		r.byKey[key] = op
	}

	return r, nil
}

func (r Registry) Lookup(resource, action string) (Operation, bool) {
	op, ok := r.byKey[registryKey(r.CanonicalResource(resource), action)]
	if !ok {
		return Operation{}, false
	}
	return cloneOperation(op), true
}

func (r Registry) CanonicalResource(resource string) string {
	if canonical, ok := r.aliases[resource]; ok {
		return canonical
	}
	return resource
}

func (r Registry) Actions(resource string) []Operation {
	canonical := r.CanonicalResource(resource)
	var out []Operation
	for _, op := range r.operations {
		if r.CanonicalResource(op.Resource) == canonical {
			out = append(out, cloneOperation(op))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Action < out[j].Action
	})
	return out
}

func (r Registry) Operations() []Operation {
	out := make([]Operation, len(r.operations))
	for i, op := range r.operations {
		out[i] = cloneOperation(op)
	}
	return out
}

func cloneOperation(op Operation) Operation {
	op.PathParams = append([]string(nil), op.PathParams...)
	op.QueryParams = append([]string(nil), op.QueryParams...)
	op.ResponseFields = append([]string(nil), op.ResponseFields...)
	return op
}

func registryKey(resource, action string) string {
	return resource + "\x00" + action
}
