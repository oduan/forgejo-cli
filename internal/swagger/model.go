package swagger

type Swagger struct {
	Swagger     string              `json:"swagger"`
	BasePath    string              `json:"basePath"`
	Paths       map[string]PathItem `json:"paths"`
	Definitions map[string]Schema   `json:"definitions"`
	Responses   map[string]Response `json:"responses"`
}

type PathItem struct {
	Get    *Operation `json:"get"`
	Post   *Operation `json:"post"`
	Put    *Operation `json:"put"`
	Patch  *Operation `json:"patch"`
	Delete *Operation `json:"delete"`
}

type Operation struct {
	Tags        []string            `json:"tags"`
	OperationID string              `json:"operationId"`
	Parameters  []Parameter         `json:"parameters"`
	Responses   map[string]Response `json:"responses"`
}

type Parameter struct {
	Name     string  `json:"name"`
	In       string  `json:"in"`
	Required bool    `json:"required"`
	Type     string  `json:"type"`
	Schema   *Schema `json:"schema"`
}

type Response struct {
	Ref         string  `json:"$ref"`
	Description string  `json:"description"`
	Schema      *Schema `json:"schema"`
}

type Schema struct {
	Ref        string            `json:"$ref"`
	Type       string            `json:"type"`
	Items      *Schema           `json:"items"`
	AllOf      []Schema          `json:"allOf"`
	Properties map[string]Schema `json:"properties"`
}
