package wahago

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestOperationCatalogMatchesBundledOpenAPI(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("internal/spec/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != OpenAPISHA256 {
		t.Fatalf("OpenAPI SHA-256 = %s, generated from %s; run go generate ./...", got, OpenAPISHA256)
	}
	var contract struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	want := map[OperationMetadata]bool{}
	for path, pathItem := range contract.Paths {
		for method, operation := range pathItem {
			method = strings.ToUpper(method)
			if operation.OperationID == "" || !isHTTPMethod(method) {
				continue
			}
			want[OperationMetadata{OperationID: operation.OperationID, Method: method, Path: path}] = true
		}
	}
	if len(Operations) != len(want) {
		t.Fatalf("generated operations = %d, OpenAPI operations = %d", len(Operations), len(want))
	}
	seen := map[OperationMetadata]bool{}
	for _, operation := range Operations {
		if !want[operation] {
			t.Errorf("generated operation absent from OpenAPI: %+v", operation)
		}
		if seen[operation] {
			t.Errorf("duplicate generated operation: %+v", operation)
		}
		seen[operation] = true
	}
	for operation := range want {
		if !seen[operation] {
			t.Errorf("OpenAPI operation not generated: %+v", operation)
		}
	}
}

func TestGeneratedAPIReferenceMatchesBundledOpenAPI(t *testing.T) {
	t.Parallel()
	specData, err := os.ReadFile("internal/spec/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	docData, err := os.ReadFile("docs/API.md")
	if err != nil {
		t.Fatal(err)
	}
	documentation := string(docData)
	sum := sha256.Sum256(specData)
	if hash := hex.EncodeToString(sum[:]); !strings.Contains(documentation, "OpenAPI SHA-256: `"+hash+"`") {
		t.Fatalf("API reference was not generated from OpenAPI SHA-256 %s; run go generate ./...", hash)
	}

	var contract struct {
		Info struct {
			Version string `json:"version"`
		} `json:"info"`
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(specData, &contract); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(documentation, "OpenAPI version: `"+contract.Info.Version+"`") {
		t.Errorf("API reference does not contain OpenAPI version %q", contract.Info.Version)
	}
	for _, pathItem := range contract.Paths {
		for method, operation := range pathItem {
			if operation.OperationID == "" || !isHTTPMethod(strings.ToUpper(method)) {
				continue
			}
			marker := "<!-- OpenAPI operation: " + operation.OperationID + " -->"
			if count := strings.Count(documentation, marker); count != 1 {
				t.Errorf("operation %q appears %d times in API reference", operation.OperationID, count)
			}
		}
	}
	for name := range contract.Components.Schemas {
		marker := "<!-- OpenAPI schema: " + name + " -->"
		if count := strings.Count(documentation, marker); count != 1 {
			t.Errorf("schema %q appears %d times in API reference", name, count)
		}
	}
}

func isHTTPMethod(method string) bool {
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD", "TRACE":
		return true
	default:
		return false
	}
}
