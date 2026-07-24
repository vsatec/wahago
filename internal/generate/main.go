// Command generate creates the public WAHA client from the bundled OpenAPI document.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

var httpMethods = map[string]bool{
	"get": true, "post": true, "put": true, "patch": true, "delete": true,
	"options": true, "head": true, "trace": true,
}

type document struct {
	OpenAPI    string                                `json:"openapi"`
	Info       info                                  `json:"info"`
	Servers    []server                              `json:"servers"`
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components components                            `json:"components"`
}

type info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type server struct {
	URL       string                    `json:"url"`
	Variables map[string]serverVariable `json:"variables"`
}

type serverVariable struct {
	Default string `json:"default"`
}

type components struct {
	Schemas map[string]schema `json:"schemas"`
}

type schema struct {
	Ref                  string            `json:"$ref"`
	Type                 string            `json:"type"`
	Format               string            `json:"format"`
	Description          string            `json:"description"`
	Nullable             bool              `json:"nullable"`
	Deprecated           bool              `json:"deprecated"`
	Enum                 []any             `json:"enum"`
	Items                *schema           `json:"items"`
	Properties           map[string]schema `json:"properties"`
	Required             json.RawMessage   `json:"required"`
	AdditionalProperties json.RawMessage   `json:"additionalProperties"`
	OneOf                []schema          `json:"oneOf"`
	AllOf                []schema          `json:"allOf"`
	Default              any               `json:"default"`
}

type operation struct {
	OperationID string                `json:"operationId"`
	Summary     string                `json:"summary"`
	Description string                `json:"description"`
	Deprecated  bool                  `json:"deprecated"`
	Parameters  []parameter           `json:"parameters"`
	RequestBody *requestBody          `json:"requestBody"`
	Responses   map[string]response   `json:"responses"`
	Security    []map[string][]string `json:"security"`
	Tags        []string              `json:"tags"`
}

type parameter struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Schema      schema `json:"schema"`
}

type requestBody struct {
	Description string               `json:"description"`
	Required    bool                 `json:"required"`
	Content     map[string]mediaType `json:"content"`
}

type response struct {
	Description string               `json:"description"`
	Content     map[string]mediaType `json:"content"`
}

type mediaType struct {
	Schema schema `json:"schema"`
}

type operationSpec struct {
	Path      string
	Method    string
	Operation operation
}

type structField struct {
	Name        string
	JSONName    string
	Type        string
	Optional    bool
	Required    bool
	Nullable    bool
	Description string
	Default     any
}

type structDef struct {
	Name        string
	Description string
	Fields      []structField
}

type enumDef struct {
	Name   string
	Base   string
	Values []any
}

type generator struct {
	doc        document
	operations []operationSpec
	structs    map[string]structDef
	enums      map[string]enumDef
}

func main() {
	specPath := flag.String("spec", "./internal/spec/openapi.json", "OpenAPI input")
	outDir := flag.String("out", ".", "output directory")
	flag.Parse()

	data, err := os.ReadFile(*specPath)
	if err != nil {
		fatal(err)
	}
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		fatal(fmt.Errorf("decode OpenAPI: %w", err))
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.") {
		fatal(fmt.Errorf("unsupported OpenAPI version %q", doc.OpenAPI))
	}

	g := &generator{doc: doc, structs: map[string]structDef{}, enums: map[string]enumDef{}}
	g.loadOperations()
	if err := g.write(filepath.Join(*outDir, "constants.go"), g.generateConstants(data)); err != nil {
		fatal(err)
	}
	if err := g.write(filepath.Join(*outDir, "models.go"), g.generateModels()); err != nil {
		fatal(err)
	}
	if err := g.write(filepath.Join(*outDir, "operations.go"), g.generateOperations()); err != nil {
		fatal(err)
	}
	if err := g.write(filepath.Join(*outDir, "operations_generated_test.go"), g.generateOperationTests()); err != nil {
		fatal(err)
	}
	if err := g.writeMarkdown(filepath.Join(*outDir, "docs", "API.md"), g.generateAPIReference(data)); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "generate:", err)
	os.Exit(1)
}

func (g *generator) write(path string, data []byte) error {
	formatted, err := format.Source(data)
	if err != nil {
		return fmt.Errorf("format %s: %w\n%s", path, err, numbered(data))
	}
	return os.WriteFile(path, formatted, 0o644)
}

func (g *generator) writeMarkdown(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", path, err)
	}
	return os.WriteFile(path, data, 0o644)
}

func numbered(data []byte) string {
	lines := strings.Split(string(data), "\n")
	for i := range lines {
		lines[i] = fmt.Sprintf("%4d %s", i+1, lines[i])
	}
	return strings.Join(lines, "\n")
}

func (g *generator) loadOperations() {
	paths := sortedKeys(g.doc.Paths)
	for _, path := range paths {
		item := g.doc.Paths[path]
		methods := sortedKeys(item)
		for _, method := range methods {
			if !httpMethods[strings.ToLower(method)] {
				continue
			}
			var op operation
			if err := json.Unmarshal(item[method], &op); err != nil {
				fatal(fmt.Errorf("decode %s %s: %w", method, path, err))
			}
			if op.OperationID == "" {
				fatal(fmt.Errorf("operation %s %s has no operationId", method, path))
			}
			g.operations = append(g.operations, operationSpec{Path: path, Method: strings.ToUpper(method), Operation: op})
		}
	}
	sort.Slice(g.operations, func(i, j int) bool {
		return g.operations[i].Operation.OperationID < g.operations[j].Operation.OperationID
	})
}

func (g *generator) generateConstants(spec []byte) []byte {
	var b bytes.Buffer
	b.WriteString("// Code generated from internal/spec/openapi.json; DO NOT EDIT.\n")
	b.WriteString("package wahago\n\n")
	b.WriteString("const (\n")
	b.WriteString("\t// BaseURLTemplate is the server template declared by the WAHA OpenAPI contract.\n")
	template := "{protocol}://{host}:{port}/{baseUrl}"
	defaultURL := "http://localhost:3000"
	if len(g.doc.Servers) > 0 {
		template = g.doc.Servers[0].URL
		vars := g.doc.Servers[0].Variables
		protocol, host, port, base := vars["protocol"].Default, vars["host"].Default, vars["port"].Default, vars["baseUrl"].Default
		defaultURL = strings.TrimRight(protocol+"://"+host+":"+port+"/"+base, "/")
	}
	fmt.Fprintf(&b, "\tBaseURLTemplate = %q\n", template)
	fmt.Fprintf(&b, "\tDefaultBaseURL = %q\n", defaultURL)
	b.WriteString("\tHeaderAPIKey = \"X-Api-Key\"\n")
	b.WriteString("\tHeaderAccept = \"Accept\"\n")
	b.WriteString("\tHeaderContentType = \"Content-Type\"\n")
	b.WriteString("\tMediaTypeJSON = \"application/json\"\n")
	b.WriteString("\tMediaTypePNG = \"image/png\"\n")
	b.WriteString("\tMediaTypeJPEG = \"image/jpeg\"\n")
	b.WriteString("\tMediaTypeMP4 = \"video/mp4\"\n")
	b.WriteString("\tMediaTypeOpus = \"audio/ogg; codecs=opus\"\n")
	for _, spec := range g.operations {
		fmt.Fprintf(&b, "\tRoute%s = %q\n", goName(spec.Operation.OperationID), spec.Path)
	}
	b.WriteString(")\n\n")
	sum := sha256.Sum256(spec)
	fmt.Fprintf(&b, "const OpenAPISHA256 = %q\n", hex.EncodeToString(sum[:]))
	fmt.Fprintf(&b, "const OpenAPIVersion = %q\n", g.doc.Info.Version)
	return b.Bytes()
}

func (g *generator) generateModels() []byte {
	// Populate all definitions first because fields can register inline types and enums.
	for _, name := range sortedKeys(g.doc.Components.Schemas) {
		g.registerStruct(goName(name), g.doc.Components.Schemas[name], g.doc.Components.Schemas[name].Description)
	}
	// Operations can also declare enums and anonymous response objects. Register
	// them before emitting this file so all request/response types are available.
	for _, spec := range g.operations {
		opName := goName(spec.Operation.OperationID)
		used := map[string]bool{}
		for _, parameter := range spec.Operation.Parameters {
			fieldName := uniqueName(goName(parameter.Name), used)
			g.goType(parameter.Schema, opName+"Request"+fieldName)
		}
		if bodySchema, _, ok := jsonBody(spec.Operation); ok {
			g.goType(bodySchema, opName+"RequestBody")
		}
		for _, status := range sortedStatusKeys(spec.Operation.Responses) {
			if responseSchema, ok := responseJSON(spec.Operation.Responses[status]); ok {
				g.goType(responseSchema, opName+"JSON"+status)
			}
		}
	}

	var b bytes.Buffer
	b.WriteString("// Code generated from internal/spec/openapi.json; DO NOT EDIT.\n")
	b.WriteString("package wahago\n\n")
	b.WriteString("// JSONUnion accepts one of the alternatives documented on its field.\n")
	b.WriteString("// It is an alias so callers can pass the corresponding generated struct directly.\n")
	b.WriteString("type JSONUnion = any\n\n")

	for _, name := range sortedKeys(g.enums) {
		e := g.enums[name]
		fmt.Fprintf(&b, "type %s %s\n\n", e.Name, e.Base)
		b.WriteString("const (\n")
		used := map[string]int{}
		for _, value := range e.Values {
			suffix := goName(fmt.Sprint(value))
			if suffix == "" || suffix == "Value" {
				suffix = "Empty"
			}
			constant := e.Name + suffix
			used[constant]++
			if used[constant] > 1 {
				constant += strconv.Itoa(used[constant])
			}
			fmt.Fprintf(&b, "\t%s %s = %s\n", constant, e.Name, literal(value))
		}
		b.WriteString(")\n\n")
	}

	for _, name := range sortedKeys(g.structs) {
		def := g.structs[name]
		writeComment(&b, def.Name, def.Description)
		fmt.Fprintf(&b, "type %s struct {\n", def.Name)
		for _, field := range def.Fields {
			writeFieldComment(&b, field.Name, field.Description)
			tag := field.JSONName
			if field.Optional {
				tag += ",omitempty"
			}
			fmt.Fprintf(&b, "\t%s %s `json:%q`\n", field.Name, field.Type, tag)
		}
		b.WriteString("}\n\n")
	}
	return b.Bytes()
}

func (g *generator) registerStruct(name string, s schema, description string) string {
	if _, exists := g.structs[name]; exists {
		return name
	}
	// Reserve the name before descending into recursive schemas.
	g.structs[name] = structDef{Name: name, Description: description}
	required := stringSet(requiredNames(s.Required))
	fields := make([]structField, 0, len(s.Properties))
	for _, jsonName := range sortedKeys(s.Properties) {
		property := s.Properties[jsonName]
		fieldName := goName(jsonName)
		fieldType := g.goType(property, name+fieldName)
		description := property.Description
		if alternatives := oneOfAlternatives(property); alternatives != "" {
			description = strings.TrimSpace(description + " One of: " + alternatives + ".")
		}
		optional := !required[jsonName] || property.Nullable
		if optional {
			fieldType = pointerTo(fieldType)
		}
		fields = append(fields, structField{Name: fieldName, JSONName: jsonName, Type: fieldType, Optional: optional, Required: required[jsonName], Nullable: property.Nullable, Description: description, Default: property.Default})
	}
	g.structs[name] = structDef{Name: name, Description: description, Fields: fields}
	return name
}

func (g *generator) goType(s schema, contextName string) string {
	if s.Ref != "" {
		return goName(refName(s.Ref))
	}
	if len(s.AllOf) == 1 {
		return g.goType(s.AllOf[0], contextName)
	}
	if len(s.OneOf) == 1 {
		return g.goType(s.OneOf[0], contextName)
	}
	if len(s.OneOf) > 1 {
		return "JSONUnion"
	}
	if len(s.Enum) > 0 {
		base := primitiveType(s)
		if base != "string" && base != "float64" && base != "int" {
			base = "string"
		}
		name := goName(contextName)
		g.enums[name] = enumDef{Name: name, Base: base, Values: s.Enum}
		return name
	}
	switch inferredType(s) {
	case "string":
		if s.Format == "binary" {
			return "[]byte"
		}
		return "string"
	case "number":
		return "float64"
	case "integer":
		return "int"
	case "boolean":
		return "bool"
	case "array":
		if s.Items == nil {
			return "[]any"
		}
		return "[]" + g.goType(*s.Items, contextName+"Item")
	case "object":
		if len(s.Properties) > 0 {
			return g.registerStruct(goName(contextName), s, s.Description)
		}
		if len(s.AdditionalProperties) > 0 && string(s.AdditionalProperties) != "true" && string(s.AdditionalProperties) != "false" {
			var valueSchema schema
			if json.Unmarshal(s.AdditionalProperties, &valueSchema) == nil {
				return "map[string]" + g.goType(valueSchema, contextName+"Value")
			}
		}
		return "map[string]any"
	default:
		return "any"
	}
}

func (g *generator) generateAPIReference(specData []byte) []byte {
	var b bytes.Buffer
	sum := sha256.Sum256(specData)
	b.WriteString("<!-- Code generated from internal/spec/openapi.json; DO NOT EDIT. -->\n")
	b.WriteString("# wahago API reference\n\n")
	fmt.Fprintf(&b, "OpenAPI version: `%s`  \n", markdownCell(g.doc.Info.Version))
	fmt.Fprintf(&b, "OpenAPI SHA-256: `%s`\n\n", hex.EncodeToString(sum[:]))
	b.WriteString("This reference documents every client method and generated model in the bundled WAHA contract. Regenerate it with `go generate ./...`.\n\n")

	b.WriteString("## Client construction\n\n")
	b.WriteString("```go\nclient, err := wahago.NewClient(options ...wahago.ClientOption)\n```\n\n")
	b.WriteString("`NewClient` uses `DefaultBaseURL` and `http.DefaultClient`. Nil options are ignored. The resulting client is safe for concurrent use after construction.\n\n")
	b.WriteString("| Option | Input | Effect | Errors |\n")
	b.WriteString("|---|---|---|---|\n")
	b.WriteString("| `WithBaseURL` | `rawURL string` | Sets an absolute server URL; a trailing slash is optional. | Invalid URL or a URL without scheme/host. |\n")
	b.WriteString("| `WithHTTPClient` | `HTTPClient` | Replaces the HTTP transport, for example to add timeouts, tracing, or retries. | Nil client. |\n")
	b.WriteString("| `WithAPIKey` | `apiKey string` | Sends the value as `X-Api-Key` on secured operations. | None. An empty key omits the header. |\n")
	b.WriteString("| `WithRequestEditor` | `RequestEditor` | Appends a hook invoked immediately before each request is sent. | Nil editor; hook failures are wrapped and returned by the operation. |\n\n")

	b.WriteString("## Responses and errors\n\n")
	b.WriteString("Every successful call returns an operation-specific response envelope. Declared HTTP statuses, including declared error statuses, return a response and a nil error. Inspect the matching `JSON<status>` or `Binary<status>` field.\n\n")
	b.WriteString("| Field | Type | Meaning |\n")
	b.WriteString("|---|---|---|\n")
	b.WriteString("| `StatusCode` | `int` | HTTP status declared by the operation. |\n")
	b.WriteString("| `ContentType` | `string` | Response `Content-Type` header. |\n")
	b.WriteString("| `Header` | `http.Header` | Clone of all response headers. |\n")
	b.WriteString("| `Body` | `[]byte` | Unmodified response body. |\n")
	b.WriteString("| `HTTPResponse` | `*http.Response` | Original response with a readable, restored body. |\n")
	b.WriteString("| `JSON<status>` | operation-specific pointer | Decoded JSON for a declared status. |\n")
	b.WriteString("| `Binary<status>` | `[]byte` | Binary payload for a declared status. |\n\n")
	b.WriteString("An undeclared HTTP status returns `*APIError`; its `StatusCode`, `Method`, route `URL`, cloned `Header`, and raw `Body` remain available through `errors.As`. Other errors cover a nil context, JSON encoding, request creation, request editors, transport execution, a nil transport response, body reads, and JSON decoding. Wrapped errors support `errors.Is`/`errors.As` where the underlying error does. The client does not validate required request fields before sending.\n\n")
	b.WriteString("```go\nvar apiErr *wahago.APIError\nif errors.As(err, &apiErr) {\n    log.Printf(\"WAHA returned %d: %s\", apiErr.StatusCode, apiErr.Body)\n}\n```\n\n")

	b.WriteString("## Operations\n\n")
	groups := map[string][]operationSpec{}
	for _, spec := range g.operations {
		tag := "Other"
		if len(spec.Operation.Tags) > 0 && strings.TrimSpace(spec.Operation.Tags[0]) != "" {
			tag = strings.TrimSpace(spec.Operation.Tags[0])
		}
		groups[tag] = append(groups[tag], spec)
	}
	for _, tag := range sortedKeys(groups) {
		fmt.Fprintf(&b, "### %s\n\n", tag)
		for _, spec := range groups[tag] {
			g.writeOperationReference(&b, spec)
		}
	}

	b.WriteString("## Model catalog\n\n")
	b.WriteString("Optional or nullable fields use pointers and `omitempty`; required fields preserve their Go zero values during JSON serialization.\n\n")
	componentSources := map[string][]string{}
	for _, sourceName := range sortedKeys(g.doc.Components.Schemas) {
		name := goName(sourceName)
		componentSources[name] = append(componentSources[name], sourceName)
	}
	b.WriteString("<a id=\"type-jsonunion\"></a>\n")
	b.WriteString("### JSONUnion\n\n`JSONUnion` is an alias for `any`. The field description lists the alternatives accepted by the OpenAPI contract.\n\n")
	for _, name := range sortedKeys(g.enums) {
		e := g.enums[name]
		fmt.Fprintf(&b, "<a id=\"type-%s\"></a>\n", strings.ToLower(name))
		fmt.Fprintf(&b, "### %s\n\n", name)
		fmt.Fprintf(&b, "Base type: `%s`. Allowed values: ", e.Base)
		values := make([]string, 0, len(e.Values))
		for _, value := range e.Values {
			values = append(values, "`"+markdownCell(fmt.Sprint(value))+"`")
		}
		b.WriteString(strings.Join(values, ", ") + ".\n\n")
	}
	for _, name := range sortedKeys(g.structs) {
		def := g.structs[name]
		for _, sourceName := range componentSources[name] {
			fmt.Fprintf(&b, "<!-- OpenAPI schema: %s -->\n", sourceName)
		}
		fmt.Fprintf(&b, "<a id=\"type-%s\"></a>\n", strings.ToLower(name))
		fmt.Fprintf(&b, "### %s\n\n", name)
		if description := markdownCell(def.Description); description != "" {
			b.WriteString(description + "\n\n")
		}
		if len(def.Fields) == 0 {
			b.WriteString("This model has no declared fields.\n\n")
			continue
		}
		b.WriteString("| Go field | JSON field | Type | Required | Nullable | Default | Description |\n")
		b.WriteString("|---|---|---|---|---|---|---|\n")
		for _, field := range def.Fields {
			required := yesNo(field.Required)
			defaultValue := "—"
			if field.Default != nil {
				defaultValue = "`" + markdownCell(literal(field.Default)) + "`"
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %s | %s | %s |\n", field.Name, markdownCell(field.JSONName), g.markdownType(field.Type), required, yesNo(field.Nullable), defaultValue, emptyDash(field.Description))
		}
		b.WriteString("\n")
	}
	return b.Bytes()
}

func (g *generator) writeOperationReference(b *bytes.Buffer, spec operationSpec) {
	opName := goName(spec.Operation.OperationID)
	fmt.Fprintf(b, "<!-- OpenAPI operation: %s -->\n", spec.Operation.OperationID)
	fmt.Fprintf(b, "#### %s\n\n", opName)
	description := strings.TrimSpace(spec.Operation.Description)
	if description == "" {
		description = strings.TrimSpace(spec.Operation.Summary)
	}
	if description == "" {
		description = "Calls " + spec.Method + " " + spec.Path + "."
	}
	b.WriteString(markdownCell(description) + "\n\n")
	fmt.Fprintf(b, "- HTTP: `%s %s`\n", spec.Method, spec.Path)
	if len(spec.Operation.Security) > 0 {
		b.WriteString("- Authentication: `X-Api-Key` when configured\n")
	} else {
		b.WriteString("- Authentication: not required by the contract\n")
	}
	if spec.Operation.Deprecated {
		b.WriteString("- Deprecated: yes\n")
	}
	b.WriteString("- Go: `func (c *Client) " + opName + "(ctx context.Context")
	if hasRequest(spec.Operation) {
		b.WriteString(", request " + opName + "Request")
	}
	b.WriteString(") (*" + opName + "Response, error)`\n\n")

	b.WriteString("**Inputs**\n\n")
	if !hasRequest(spec.Operation) {
		b.WriteString("No request value. The method only receives `context.Context`.\n\n")
	} else {
		b.WriteString("| Go field | HTTP/JSON name | Location | Type | Required | Nullable | Description |\n")
		b.WriteString("|---|---|---|---|---|---|---|\n")
		used := map[string]bool{}
		for _, parameter := range spec.Operation.Parameters {
			fieldName := uniqueName(goName(parameter.Name), used)
			fieldType := g.goType(parameter.Schema, opName+"Request"+fieldName)
			if !parameter.Required || parameter.Schema.Nullable {
				fieldType = pointerTo(fieldType)
			}
			fmt.Fprintf(b, "| `%s` | `%s` | `%s` | %s | %s | %s | %s |\n", fieldName, markdownCell(parameter.Name), parameter.In, g.markdownType(fieldType), yesNo(parameter.Required), yesNo(parameter.Schema.Nullable), emptyDash(parameter.Description))
		}
		if bodySchema, required, ok := jsonBody(spec.Operation); ok {
			bodyType := g.goType(bodySchema, opName+"RequestBody")
			if !required || bodySchema.Nullable {
				bodyType = pointerTo(bodyType)
			}
			fmt.Fprintf(b, "| `Body` | JSON document | `body` | %s | %s | %s | %s |\n", g.markdownType(bodyType), yesNo(required), yesNo(bodySchema.Nullable), emptyDash(spec.Operation.RequestBody.Description))
		}
		b.WriteString("\n")
	}

	b.WriteString("**Outputs**\n\n")
	b.WriteString("| Status | Content type | Typed field | Type | Description |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, status := range sortedStatusKeys(spec.Operation.Responses) {
		response := spec.Operation.Responses[status]
		jsonSchema, hasJSON := responseJSON(response)
		if hasJSON {
			fmt.Fprintf(b, "| `%s` | `application/json` | `JSON%s` | %s | %s |\n", status, status, g.markdownType(pointerTo(g.goType(jsonSchema, opName+"JSON"+status))), emptyDash(response.Description))
		}
		binaryMedia := make([]string, 0)
		for _, media := range sortedKeys(response.Content) {
			if media != "application/json" {
				binaryMedia = append(binaryMedia, "`"+markdownCell(media)+"`")
			}
		}
		if len(binaryMedia) > 0 {
			fmt.Fprintf(b, "| `%s` | %s | `Binary%s` | `[]byte` | %s |\n", status, strings.Join(binaryMedia, ", "), status, emptyDash(response.Description))
		}
		if !hasJSON && len(binaryMedia) == 0 {
			fmt.Fprintf(b, "| `%s` | — | — | — | %s |\n", status, emptyDash(response.Description))
		}
	}
	b.WriteString("\n**Errors:** undeclared HTTP statuses return `*APIError`; request construction, editing, transport, reading, encoding, and decoding failures return wrapped errors as described in [Responses and errors](#responses-and-errors).\n\n")
}

func (g *generator) markdownType(typ string) string {
	base := typ
	for {
		switch {
		case strings.HasPrefix(base, "*"):
			base = strings.TrimPrefix(base, "*")
		case strings.HasPrefix(base, "[]"):
			base = strings.TrimPrefix(base, "[]")
		case strings.HasPrefix(base, "map[string]"):
			base = strings.TrimPrefix(base, "map[string]")
		default:
			if base == "JSONUnion" {
				return fmt.Sprintf("[`%s`](#type-jsonunion)", markdownCell(typ))
			}
			if _, ok := g.structs[base]; ok {
				return fmt.Sprintf("[`%s`](#type-%s)", markdownCell(typ), strings.ToLower(base))
			}
			if _, ok := g.enums[base]; ok {
				return fmt.Sprintf("[`%s`](#type-%s)", markdownCell(typ), strings.ToLower(base))
			}
			return "`" + markdownCell(typ) + "`"
		}
	}
}

func markdownCell(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	return strings.ReplaceAll(value, "|", "\\|")
}

func emptyDash(value string) string {
	if value = markdownCell(value); value != "" {
		return value
	}
	return "—"
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func (g *generator) generateOperations() []byte {
	var b bytes.Buffer
	b.WriteString("// Code generated from internal/spec/openapi.json; DO NOT EDIT.\n")
	b.WriteString("package wahago\n\n")
	b.WriteString("import (\n\t\"context\"\n\t\"net/http\"\n\t\"net/url\"\n\t\"strings\"\n)\n\n")
	b.WriteString("// OperationMetadata identifies one operation in the bundled contract.\n")
	b.WriteString("type OperationMetadata struct { OperationID, Method, Path string }\n\n")
	b.WriteString("// Operations lists every operation implemented by Client.\n")
	b.WriteString("var Operations = []OperationMetadata{\n")
	for _, spec := range g.operations {
		fmt.Fprintf(&b, "\t{OperationID: %q, Method: %q, Path: %q},\n", spec.Operation.OperationID, spec.Method, spec.Path)
	}
	b.WriteString("}\n\n")

	for _, spec := range g.operations {
		g.writeOperationTypes(&b, spec)
		g.writeOperationMethod(&b, spec)
	}
	return b.Bytes()
}

func (g *generator) writeOperationTypes(b *bytes.Buffer, spec operationSpec) {
	opName := goName(spec.Operation.OperationID)
	if hasRequest(spec.Operation) {
		writeComment(b, opName+"Request", "contains all path, query, and body inputs for "+spec.Operation.OperationID+".")
		fmt.Fprintf(b, "type %sRequest struct {\n", opName)
		used := map[string]bool{}
		for _, parameter := range spec.Operation.Parameters {
			fieldName := uniqueName(goName(parameter.Name), used)
			fieldType := g.goType(parameter.Schema, opName+"Request"+fieldName)
			if !parameter.Required || parameter.Schema.Nullable {
				fieldType = pointerTo(fieldType)
			}
			writeFieldComment(b, fieldName, parameter.Description)
			fmt.Fprintf(b, "\t%s %s\n", fieldName, fieldType)
		}
		if bodySchema, required, ok := jsonBody(spec.Operation); ok {
			bodyType := g.goType(bodySchema, opName+"RequestBody")
			if !required || bodySchema.Nullable {
				bodyType = pointerTo(bodyType)
			}
			fmt.Fprintf(b, "\tBody %s\n", bodyType)
		}
		b.WriteString("}\n\n")
	}

	fmt.Fprintf(b, "// %sResponse contains every response variant declared for %s.\n", opName, spec.Operation.OperationID)
	fmt.Fprintf(b, "type %sResponse struct {\n", opName)
	b.WriteString("\tStatusCode int\n\tContentType string\n\tHeader http.Header\n\tBody []byte\n\tHTTPResponse *http.Response\n")
	for _, status := range sortedStatusKeys(spec.Operation.Responses) {
		jsonSchema, hasJSON := responseJSON(spec.Operation.Responses[status])
		if hasJSON {
			fmt.Fprintf(b, "\tJSON%s *%s\n", status, g.goType(jsonSchema, opName+"JSON"+status))
		}
		if responseHasBinary(spec.Operation.Responses[status]) {
			fmt.Fprintf(b, "\tBinary%s []byte\n", status)
		}
	}
	b.WriteString("}\n\n")
}

func (g *generator) writeOperationMethod(b *bytes.Buffer, spec operationSpec) {
	opName := goName(spec.Operation.OperationID)
	description := strings.TrimSpace(spec.Operation.Summary)
	if description == "" {
		description = "calls " + spec.Method + " " + spec.Path + "."
	}
	if spec.Operation.Deprecated {
		description = "Deprecated: " + description
	}
	writeComment(b, opName, description)
	fmt.Fprintf(b, "func (c *Client) %s(ctx context.Context", opName)
	if hasRequest(spec.Operation) {
		fmt.Fprintf(b, ", request %sRequest", opName)
	}
	fmt.Fprintf(b, ") (*%sResponse, error) {\n", opName)
	fmt.Fprintf(b, "\tpath := Route%s\n", opName)
	used := map[string]bool{}
	for _, parameter := range spec.Operation.Parameters {
		fieldName := uniqueName(goName(parameter.Name), used)
		if parameter.In == "path" {
			value := "request." + fieldName
			if !parameter.Required || parameter.Schema.Nullable {
				b.WriteString("\tif " + value + " != nil {\n")
				fmt.Fprintf(b, "\t\tpath = strings.ReplaceAll(path, %q, url.PathEscape(formatParameter(*%s)))\n", "{"+parameter.Name+"}", value)
				b.WriteString("\t}\n")
			} else {
				fmt.Fprintf(b, "\tpath = strings.ReplaceAll(path, %q, url.PathEscape(formatParameter(%s)))\n", "{"+parameter.Name+"}", value)
			}
		}
	}
	b.WriteString("\tquery := url.Values{}\n")
	used = map[string]bool{}
	for _, parameter := range spec.Operation.Parameters {
		fieldName := uniqueName(goName(parameter.Name), used)
		if parameter.In != "query" {
			continue
		}
		value := "request." + fieldName
		isArray := inferredType(parameter.Schema) == "array"
		if !parameter.Required || parameter.Schema.Nullable {
			fmt.Fprintf(b, "\tif %s != nil {\n", value)
			if isArray {
				fmt.Fprintf(b, "\t\tfor _, item := range *%s { query.Add(%q, formatParameter(item)) }\n", value, parameter.Name)
			} else {
				fmt.Fprintf(b, "\t\tquery.Add(%q, formatParameter(*%s))\n", parameter.Name, value)
			}
			b.WriteString("\t}\n")
		} else if isArray {
			fmt.Fprintf(b, "\tfor _, item := range %s { query.Add(%q, formatParameter(item)) }\n", value, parameter.Name)
		} else {
			fmt.Fprintf(b, "\tquery.Add(%q, formatParameter(%s))\n", parameter.Name, value)
		}
	}
	bodyExpression := "nil"
	if _, _, ok := jsonBody(spec.Operation); ok {
		bodyExpression = "request.Body"
	}
	secured := len(spec.Operation.Security) > 0
	fmt.Fprintf(b, "\traw, err := c.do(ctx, %q, path, query, %s, %t)\n", spec.Method, bodyExpression, secured)
	b.WriteString("\tif err != nil { return nil, err }\n")
	fmt.Fprintf(b, "\tresult := &%sResponse{StatusCode: raw.response.StatusCode, ContentType: raw.response.Header.Get(HeaderContentType), Header: raw.response.Header.Clone(), Body: append([]byte(nil), raw.body...), HTTPResponse: raw.response}\n", opName)
	b.WriteString("\tswitch raw.response.StatusCode {\n")
	for _, status := range sortedStatusKeys(spec.Operation.Responses) {
		statusCode, _ := strconv.Atoi(status)
		resp := spec.Operation.Responses[status]
		jsonSchema, hasJSON := responseJSON(resp)
		hasBinary := responseHasBinary(resp)
		fmt.Fprintf(b, "\tcase %d:\n", statusCode)
		if hasJSON {
			jsonType := g.goType(jsonSchema, opName+"JSON"+status)
			if hasBinary {
				b.WriteString("\t\tif strings.HasPrefix(result.ContentType, MediaTypeJSON) {\n")
			}
			fmt.Fprintf(b, "\t\t\tvar decoded %s\n", jsonType)
			b.WriteString("\t\t\tif err := decodeJSON(raw.body, &decoded); err != nil { return nil, err }\n")
			fmt.Fprintf(b, "\t\t\tresult.JSON%s = &decoded\n", status)
			if hasBinary {
				b.WriteString("\t\t} else {\n")
				fmt.Fprintf(b, "\t\t\tresult.Binary%s = append([]byte(nil), raw.body...)\n", status)
				b.WriteString("\t\t}\n")
			}
		} else if hasBinary {
			fmt.Fprintf(b, "\t\tresult.Binary%s = append([]byte(nil), raw.body...)\n", status)
		}
		b.WriteString("\t\treturn result, nil\n")
	}
	b.WriteString("\tdefault:\n")
	fmt.Fprintf(b, "\t\treturn nil, unexpectedStatus(%q, path, raw)\n", spec.Method)
	b.WriteString("\t}\n}\n\n")
}

func (g *generator) generateOperationTests() []byte {
	var b bytes.Buffer
	b.WriteString("// Code generated from internal/spec/openapi.json; DO NOT EDIT.\n")
	b.WriteString("package wahago\n\n")
	b.WriteString("import (\n\t\"context\"\n\t\"io\"\n\t\"net/http\"\n\t\"strings\"\n\t\"testing\"\n)\n\n")
	b.WriteString(`type generatedOperationTransport func(*http.Request) (*http.Response, error)

func (transport generatedOperationTransport) Do(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func operationTestClient(t *testing.T, method string, status int, contentType, responseBody string, expectBody, secured bool) *Client {
	t.Helper()
	transport := generatedOperationTransport(func(request *http.Request) (*http.Response, error) {
		if request.Method != method { t.Errorf("method = %s, want %s", request.Method, method) }
		if got := request.Header.Get(HeaderAPIKey); secured && got != "test-key" { t.Errorf("API key = %q", got) }
		if got := request.Header.Get(HeaderAPIKey); !secured && got != "" { t.Errorf("unexpected API key = %q", got) }
		if expectBody && request.Header.Get(HeaderContentType) != MediaTypeJSON { t.Errorf("content type = %q", request.Header.Get(HeaderContentType)) }
		header := make(http.Header)
		header.Set(HeaderContentType, contentType)
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(responseBody)), Request: request}, nil
	})
	client, err := NewClient(WithBaseURL("http://example.test"), WithHTTPClient(transport), WithAPIKey("test-key"))
	if err != nil { t.Fatal(err) }
	return client
}

`)
	for _, spec := range g.operations {
		opName := goName(spec.Operation.OperationID)
		status := sortedStatusKeys(spec.Operation.Responses)[0]
		statusCode, _ := strconv.Atoi(status)
		resp := spec.Operation.Responses[status]
		contentType, fixture := "", ""
		if s, ok := responseJSON(resp); ok {
			contentType, fixture = "application/json", fixtureFor(s)
		} else if responseHasBinary(resp) {
			contentType, fixture = firstBinaryMedia(resp), "binary"
		}
		fmt.Fprintf(&b, "func Test%s(t *testing.T) {\n", opName)
		b.WriteString("\tt.Parallel()\n")
		fmt.Fprintf(&b, "\tclient := operationTestClient(t, %q, %d, %q, %q, %t, %t)\n", spec.Method, statusCode, contentType, fixture, spec.Operation.RequestBody != nil, len(spec.Operation.Security) > 0)
		fmt.Fprintf(&b, "\tresponse, err := client.%s(context.Background()", opName)
		if hasRequest(spec.Operation) {
			fmt.Fprintf(&b, ", %sRequest{}", opName)
		}
		b.WriteString(")\n")
		b.WriteString("\tif err != nil { t.Fatal(err) }\n")
		fmt.Fprintf(&b, "\tif response.StatusCode != %d { t.Fatalf(\"status = %%d\", response.StatusCode) }\n", statusCode)
		b.WriteString("}\n\n")
	}
	return b.Bytes()
}

func hasRequest(op operation) bool { return len(op.Parameters) > 0 || op.RequestBody != nil }

func jsonBody(op operation) (schema, bool, bool) {
	if op.RequestBody == nil {
		return schema{}, false, false
	}
	media, ok := op.RequestBody.Content["application/json"]
	if !ok {
		return schema{}, false, false
	}
	return media.Schema, op.RequestBody.Required, true
}

func responseJSON(resp response) (schema, bool) {
	media, ok := resp.Content["application/json"]
	return media.Schema, ok
}

func responseHasBinary(resp response) bool {
	for media := range resp.Content {
		if media != "application/json" {
			return true
		}
	}
	return false
}

func firstBinaryMedia(resp response) string {
	for _, media := range sortedKeys(resp.Content) {
		if media != "application/json" {
			return media
		}
	}
	return "application/octet-stream"
}

func fixtureFor(s schema) string {
	if s.Ref != "" || len(s.AllOf) > 0 || len(s.OneOf) > 1 || inferredType(s) == "object" {
		return "{}"
	}
	if len(s.OneOf) == 1 {
		return fixtureFor(s.OneOf[0])
	}
	switch inferredType(s) {
	case "array":
		return "[]"
	case "string":
		return `"value"`
	case "number", "integer":
		return "0"
	case "boolean":
		return "false"
	default:
		return "null"
	}
}

func inferredType(s schema) string {
	if s.Type != "" {
		return s.Type
	}
	if s.Ref != "" || len(s.AllOf) > 0 || len(s.OneOf) > 0 {
		return "object"
	}
	if len(s.Properties) > 0 || len(s.AdditionalProperties) > 0 {
		return "object"
	}
	switch s.Default.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	}
	return ""
}

func primitiveType(s schema) string {
	switch inferredType(s) {
	case "number":
		return "float64"
	case "integer":
		return "int"
	default:
		return "string"
	}
}

func pointerTo(typ string) string {
	if typ == "any" {
		return "*any"
	}
	return "*" + typ
}

func refName(ref string) string {
	parts := strings.Split(ref, "/")
	return parts[len(parts)-1]
}

func oneOfAlternatives(s schema) string {
	if len(s.OneOf) == 0 && s.Items != nil {
		s = *s.Items
	}
	if len(s.OneOf) < 2 {
		return ""
	}
	names := make([]string, 0, len(s.OneOf))
	for _, alternative := range s.OneOf {
		if alternative.Ref != "" {
			names = append(names, goName(refName(alternative.Ref)))
		} else {
			names = append(names, guesstimateTypeName(alternative))
		}
	}
	return strings.Join(names, ", ")
}

func guesstimateTypeName(s schema) string {
	typ := inferredType(s)
	if typ == "" {
		return "JSON value"
	}
	return typ
}

func goName(value string) string {
	var b strings.Builder
	upper := true
	for _, r := range value {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			upper = true
			continue
		}
		if upper {
			r = unicode.ToUpper(r)
			upper = false
		}
		b.WriteRune(r)
	}
	name := b.String()
	if name == "" {
		return "Value"
	}
	if unicode.IsDigit(rune(name[0])) {
		name = "Value" + name
	}
	replacements := []struct{ old, new string }{
		{"Waha", "WAHA"}, {"Api", "API"}, {"Http", "HTTP"}, {"Url", "URL"},
		{"Hmac", "HMAC"}, {"Dto", "DTO"}, {"Cpu", "CPU"}, {"Qr", "QR"},
		{"Lid", "LID"}, {"Pn", "PN"}, {"Ids", "IDs"}, {"Id", "ID"},
	}
	for _, replacement := range replacements {
		name = strings.ReplaceAll(name, replacement.old, replacement.new)
	}
	return name
}

func uniqueName(name string, used map[string]bool) string {
	base := name
	for i := 2; used[name]; i++ {
		name = base + strconv.Itoa(i)
	}
	used[name] = true
	return name
}

func literal(value any) string {
	switch typed := value.(type) {
	case string:
		return strconv.Quote(typed)
	case float64:
		return strconv.FormatFloat(typed, 'g', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	default:
		encoded, _ := json.Marshal(typed)
		return string(encoded)
	}
}

func writeComment(b *bytes.Buffer, name, description string) {
	description = cleanDescription(description)
	if description == "" {
		description = "is generated from the WAHA OpenAPI contract."
	}
	fmt.Fprintf(b, "// %s %s\n", name, description)
}

func writeFieldComment(b *bytes.Buffer, name, description string) {
	if description = cleanDescription(description); description != "" {
		fmt.Fprintf(b, "\t// %s %s\n", name, description)
	}
}

func cleanDescription(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "*/", "* /")
	if value != "" && !strings.HasSuffix(value, ".") {
		value += "."
	}
	return value
}

func stringSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func requiredNames(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var names []string
	_ = json.Unmarshal(raw, &names)
	return names
}

func sortedKeys[M ~map[string]V, V any](values M) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedStatusKeys(values map[string]response) []string {
	keys := sortedKeys(values)
	sort.Slice(keys, func(i, j int) bool {
		a, _ := strconv.Atoi(keys[i])
		b, _ := strconv.Atoi(keys[j])
		return a < b
	})
	return keys
}
