package registry

const GeneratedAPIBasePath = "/api/v1"

var GeneratedOperations = []Operation{
	{Resource: "user", Action: "current", Method: "GET", Path: "/user", OperationID: "userGetCurrent"},
	{Resource: "repository", Action: "get", Method: "GET", Path: "/repos/{owner}/{repo}", OperationID: "repoGet", PathParams: []string{"owner", "repo"}},
}

var GeneratedAliases = map[string]string{
	"org":  "organization",
	"repo": "repository",
}

func Generated() (Registry, error) { return New(GeneratedOperations, GeneratedAliases) }
