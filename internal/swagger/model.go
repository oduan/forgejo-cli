package swagger

type Swagger struct {
	Swagger  string              `json:"swagger"`
	BasePath string              `json:"basePath"`
	Paths    map[string]PathItem `json:"paths"`
}

type PathItem struct {
	Get    *Operation `json:"get"`
	Post   *Operation `json:"post"`
	Put    *Operation `json:"put"`
	Patch  *Operation `json:"patch"`
	Delete *Operation `json:"delete"`
}

type Operation struct {
	Tags        []string    `json:"tags"`
	OperationID string      `json:"operationId"`
	Parameters  []Parameter `json:"parameters"`
}

type Parameter struct {
	Name     string         `json:"name"`
	In       string         `json:"in"`
	Required bool           `json:"required"`
	Type     string         `json:"type"`
	Schema   map[string]any `json:"schema"`
}
