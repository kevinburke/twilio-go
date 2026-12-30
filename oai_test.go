package twilio

// TestOpenAPI exercises the public client against Twilio's core REST API.
// The bundled snapshot keeps ordinary tests offline. TWILIO_OAI_DIR selects
// a local checkout of twilio/twilio-oai to check a different revision.

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	gotypes "github.com/kevinburke/go-types"
)

type oaiServer struct {
	URL string `json:"url"`
}

// openAPISpec is the subset of the OpenAPI document we need to read.
type openAPISpec struct {
	Servers    []oaiServer `json:"servers"`
	Components struct {
		Schemas map[string]openAPISchema `json:"schemas"`
	} `json:"components"`
	// The value is a map whose keys are HTTP methods ("get", "post", ...)
	// alongside non-operation keys ("servers", "description", "x-twilio"), so
	// it is kept raw and decoded per-method below.
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

type openAPISchema struct {
	Type       string                     `json:"type"`
	Ref        string                     `json:"$ref"`
	Properties map[string]openAPIProperty `json:"properties"`
}

type openAPIProperty struct {
	Type   string `json:"type"`
	Ref    string `json:"$ref"`
	Format string `json:"format"`
	Items  struct {
		Type string `json:"type"`
		Ref  string `json:"$ref"`
	} `json:"items"`
}

type oaiCall func(url.Values) (any, error)

type oaiOperation struct {
	Servers     []oaiServer `json:"servers"`
	ID          string      `json:"operationId"`
	RequestBody struct {
		Content struct {
			Form struct {
				Examples map[string]struct {
					Value map[string]any `json:"value"`
				} `json:"examples"`
			} `json:"application/x-www-form-urlencoded"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Content struct {
			JSON oaiResponse `json:"application/json"`
		} `json:"content"`
	} `json:"responses"`
}

type oaiResponse struct {
	Schema   openAPISchema `json:"schema"`
	Examples map[string]struct {
		Value json.RawMessage `json:"value"`
	} `json:"examples"`
}

// These fields are declared as numbers but returned as strings in the
// examples. Scope the exception to the Go field and this exact mismatch.
var quotedNumbers = map[string]bool{
	"CallRecording.price":       true,
	"Transcription.price":       true,
	"UsageRecord.price":         true,
	"AvailableNumber.latitude":  true,
	"AvailableNumber.longitude": true,
}

func loadSpec(t *testing.T) *openAPISpec {
	t.Helper()
	const filename = "twilio_api_v2010.json"
	dir := os.Getenv("TWILIO_OAI_DIR")
	path := filepath.Join("testdata", "twilio-oai", filename+".gz")
	if dir != "" {
		path = filepath.Join(dir, "spec", "json", filename)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var reader io.Reader = f
	if dir == "" {
		gz, err := gzip.NewReader(f)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		defer gz.Close()
		reader = gz
	}
	b, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	spec := new(openAPISpec)
	if err := json.Unmarshal(b, spec); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(spec.Servers) == 0 || len(spec.Paths) == 0 || len(spec.Components.Schemas) == 0 {
		t.Fatalf("%s: expected OpenAPI servers, paths and schemas", path)
	}
	return spec
}

// jsonFields returns the struct fields keyed by their json tag names, recursing
// into embedded structs.
func jsonFields(typ reflect.Type) map[string]reflect.StructField {
	fields := make(map[string]reflect.StructField)
	for f := range typ.Fields() {
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			maps.Copy(fields, jsonFields(f.Type))
			continue
		}
		tag := f.Tag.Get("json")
		if !f.IsExported() || tag == "" || tag == "-" {
			continue
		}
		tag = strings.Split(tag, ",")[0]
		if tag == "" {
			continue
		}
		fields[tag] = f
	}
	return fields
}

func schemaTypeForProperty(spec *openAPISpec, prop openAPIProperty) string {
	if prop.Type != "" {
		return prop.Type
	}
	if prop.Ref == "" {
		return ""
	}
	name := strings.TrimPrefix(prop.Ref, "#/components/schemas/")
	schema := spec.Components.Schemas[name]
	return schema.Type
}

func schemaTypeLabel(spec *openAPISpec, prop openAPIProperty) string {
	if prop.Ref != "" {
		name := strings.TrimPrefix(prop.Ref, "#/components/schemas/")
		refType := spec.Components.Schemas[name].Type
		if refType != "" {
			return prop.Ref + " (" + refType + ")"
		}
		return prop.Ref
	}
	if prop.Type == "array" && prop.Items.Ref != "" {
		return "array of " + prop.Items.Ref
	}
	if prop.Type == "array" && prop.Items.Type != "" {
		return "array of " + prop.Items.Type
	}
	return prop.Type
}

func deref(typ reflect.Type) reflect.Type {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ
}

func schemaTypeCompatible(spec *openAPISpec, fieldType reflect.Type, prop openAPIProperty) bool {
	typ := deref(fieldType)
	schemaType := schemaTypeForProperty(spec, prop)
	switch schemaType {
	case "":
		if prop.Ref != "" {
			return false
		}
		// Some schemas intentionally omit a primitive type for free-form JSON
		// objects such as encryption_details and call event payloads.
		return true
	case "string":
		return typ.Kind() == reflect.String ||
			typ == reflect.TypeFor[TwilioTime]() ||
			typ == reflect.TypeFor[TwilioDuration]() ||
			typ == reflect.TypeFor[TwilioDurationMS]() ||
			typ == reflect.TypeFor[Segments]() ||
			typ == reflect.TypeFor[NumMedia]() ||
			typ == reflect.TypeFor[NullAnsweredBy]() ||
			typ == reflect.TypeFor[gotypes.NullString]()
	case "integer":
		switch typ.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return true
		default:
			return false
		}
	case "number":
		switch typ.Kind() {
		case reflect.Float32, reflect.Float64:
			return true
		default:
			return false
		}
	case "boolean":
		return typ.Kind() == reflect.Bool
	case "object":
		return typ.Kind() == reflect.Map ||
			typ.Kind() == reflect.Struct ||
			typ == reflect.TypeFor[json.RawMessage]()
	case "array":
		if typ.Kind() != reflect.Slice && typ.Kind() != reflect.Array {
			return false
		}
		return schemaTypeCompatible(spec, typ.Elem(), openAPIProperty{Type: prop.Items.Type, Ref: prop.Items.Ref})
	default:
		return false
	}
}

// assertSchemaCoverage checks all declared properties, including optional
// ones that are absent from every example.
func assertSchemaCoverage(t *testing.T, spec *openAPISpec, ref string, typ reflect.Type) {
	t.Helper()
	name := strings.TrimPrefix(ref, "#/components/schemas/")
	schema, ok := spec.Components.Schemas[name]
	if !ok || len(schema.Properties) == 0 {
		t.Fatalf("missing or empty response schema %q", ref)
	}
	fields := jsonFields(typ)
	var missing []string
	for prop, def := range schema.Properties {
		field, ok := fields[prop]
		if !ok {
			missing = append(missing, prop)
			continue
		}

		key := typ.Name() + "." + prop
		if quotedNumbers[key] {
			if def.Type != "number" || field.Type.Kind() != reflect.String {
				t.Errorf("stale quoted number exception for %s (%s)", key, name)
			}
			continue
		}
		if !schemaTypeCompatible(spec, field.Type, def) {
			t.Errorf("%s.%s (%s.%s) has Go field type %s, incompatible with spec type %s",
				typ.Name(), field.Name, name, prop, field.Type, schemaTypeLabel(spec, def))
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Errorf("%s (%s) is missing struct fields for spec properties: %s",
			typ.Name(), name, strings.Join(missing, ", "))
	}
}

// oaiTransport records the actual request and returns a single example.
// It never forwards a request to the network.
type oaiTransport struct {
	request *http.Request
	status  int
	body    json.RawMessage
}

func (tr *oaiTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if tr.request != nil {
		return nil, fmt.Errorf("unexpected second request to %s", req.URL)
	}
	tr.request = req
	if req.Body != nil {
		defer req.Body.Close()
	}
	if err := req.ParseForm(); err != nil {
		return nil, err
	}
	return &http.Response{
		Request:    req,
		StatusCode: tr.status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(tr.body)),
	}, nil
}

func TestOpenAPI(t *testing.T) {
	spec := loadSpec(t)
	tr := new(oaiTransport)
	client := NewClient("AccountSid", "test", &http.Client{Transport: tr})
	operations := coreOperations(t.Context(), client)
	stripBraces := strings.NewReplacer("{", "", "}", "")
	for path, methods := range spec.Paths {
		// A path or an operation can override the document's base URL.
		base := spec.Servers[0].URL
		if raw, ok := methods["servers"]; ok {
			var servers []oaiServer
			if err := json.Unmarshal(raw, &servers); err != nil {
				t.Fatalf("%s servers: %v", path, err)
			}
			if len(servers) > 0 {
				base = servers[0].URL
			}
		}
		for method, raw := range methods {
			switch method {
			case "get", "post", "put", "delete", "patch", "options", "head", "trace":
			default:
				continue
			}
			var op oaiOperation
			if err := json.Unmarshal(raw, &op); err != nil {
				t.Fatalf("%s %s: %v", method, path, err)
			}
			call, ok := operations[op.ID]
			if !ok {
				t.Errorf("%s %s: missing client test or duplicate operationId %q", method, path, op.ID)
				continue
			}
			delete(operations, op.ID)
			t.Run(op.ID, func(t *testing.T) {
				server := base
				if len(op.Servers) > 0 {
					server = op.Servers[0].URL
				}
				wantURL := server + stripBraces.Replace(path)
				op.check(t, spec, tr, call, strings.ToUpper(method), wantURL)
			})
		}
	}
	for id := range operations {
		t.Errorf("client test for %q has no matching operation in spec", id)
	}
}

// Twilio pairs each POST response with a form example of the same name.
// List methods also need to pass query parameters through unchanged.
func (op *oaiOperation) parameters(t *testing.T, method, example string) url.Values {
	t.Helper()
	if method == http.MethodGet && strings.HasPrefix(op.ID, "List") {
		return url.Values{"PageSize": {"5"}, "PageToken": {"a+b & c"}}
	}
	if method != http.MethodPost {
		return nil
	}
	form, ok := op.RequestBody.Content.Form.Examples[example]
	if !ok || form.Value == nil {
		t.Fatalf("missing request form for example %q", example)
	}
	data := make(url.Values)
	for key, value := range form.Value {
		if list, ok := value.([]any); ok {
			for _, v := range list {
				data.Add(key, fmt.Sprint(v))
			}
		} else {
			data.Set(key, fmt.Sprint(value))
		}
	}
	return data
}

func (op *oaiOperation) check(t *testing.T, spec *openAPISpec, tr *oaiTransport, call oaiCall, method, wantURL string) {
	tested := false
	for code, resp := range op.Responses {
		status, err := strconv.Atoi(code)
		if err != nil || status < 200 || status >= 400 {
			continue
		}
		tested = true
		if status == http.StatusNoContent {
			if got := tr.invoke(t, call, method, wantURL, nil, status, nil); got != nil {
				t.Errorf("unexpected result for 204: %T", got)
			}
			continue
		}
		response := resp.Content.JSON
		if len(response.Examples) == 0 {
			t.Fatalf("no examples for HTTP %s", code)
		}
		for name, example := range response.Examples {
			t.Run(name, func(t *testing.T) {
				params := op.parameters(t, method, name)
				result := tr.invoke(t, call, method, wantURL, params, status, example.Value)
				response.check(t, spec, example.Value, result)
			})
		}
	}
	if !tested {
		t.Error("no successful responses in spec")
	}
}

func (tr *oaiTransport) invoke(t *testing.T, call oaiCall, method, wantURL string, params url.Values, status int, body json.RawMessage) any {
	t.Helper()
	*tr = oaiTransport{status: status, body: body}
	want := params.Encode()
	result, err := call(params)
	if err != nil {
		t.Fatal(err)
	}
	req := tr.request
	if req == nil {
		t.Fatal("method made no request")
	}
	if req.Method != method || req.URL.Scheme+"://"+req.URL.Host+req.URL.EscapedPath() != wantURL {
		t.Errorf("got %s %s, want %s %s", req.Method, req.URL, method, wantURL)
	}
	if id, token, ok := req.BasicAuth(); !ok || id != "AccountSid" || token != "test" {
		t.Error("missing or incorrect account credentials")
	}
	if !strings.HasPrefix(req.UserAgent(), userAgent) {
		t.Errorf("unexpected user agent %q", req.UserAgent())
	}
	got := req.URL.Query()
	if method == http.MethodPost {
		if req.URL.RawQuery != "" {
			t.Errorf("unexpected POST query %q", req.URL.RawQuery)
		}
		got = req.PostForm
	}
	if got.Encode() != want {
		t.Errorf("request parameters %q, want %q", got.Encode(), want)
	}
	return result
}

func (response *oaiResponse) check(t *testing.T, spec *openAPISpec, body json.RawMessage, result any) {
	t.Helper()
	value := reflect.Indirect(reflect.ValueOf(result))
	if value.Kind() != reflect.Struct {
		t.Fatalf("expected a resource or page, got %T", result)
	}
	schema := response.Schema
	if schema.Ref != "" {
		assertSchemaCoverage(t, spec, schema.Ref, value.Type())
		assertExample(t, body, value)
		return
	}
	for name, prop := range schema.Properties {
		if prop.Type == "array" && prop.Items.Ref != "" {
			assertListExample(t, spec, name, prop.Items.Ref, body, value)
			return
		}
	}
	t.Fatal("expected an instance or list response schema")
}

// Decode each resource strictly, then check that the public method returned
// that value. The wrapper's pagination metadata is separate from the model.
func assertExample(t *testing.T, raw json.RawMessage, got reflect.Value) {
	t.Helper()
	if !got.IsValid() {
		t.Fatal("nil resource in response")
	}
	want := reflect.New(got.Type())
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(want.Interface()); err != nil {
		t.Fatalf("decoding %s: %v", got.Type(), err)
	}
	if !reflect.DeepEqual(got.Interface(), want.Elem().Interface()) {
		t.Errorf("returned %s differs from example", got.Type())
	}
}

func assertListExample(t *testing.T, spec *openAPISpec, name, ref string, raw json.RawMessage, page reflect.Value) {
	t.Helper()
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		t.Fatal(err)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(wrapper[name], &items); err != nil {
		t.Fatalf("list %q: %v", name, err)
	}
	if items == nil {
		t.Fatalf("list %q is null", name)
	}
	field, ok := jsonFields(page.Type())[name]
	if !ok {
		// Some early page types rely on encoding/json's case-insensitive
		// matching for exported fields without a JSON tag.
		field, ok = page.Type().FieldByNameFunc(func(n string) bool { return strings.EqualFold(n, name) })
		ok = ok && field.IsExported() && field.Tag.Get("json") == ""
	}
	if !ok || field.Type.Kind() != reflect.Slice {
		t.Fatalf("%s has no slice for %q", page.Type(), name)
	}
	values := page.FieldByIndex(field.Index)
	assertSchemaCoverage(t, spec, ref, deref(field.Type.Elem()))
	if values.Len() != len(items) {
		t.Fatalf("got %d %s, want %d", values.Len(), name, len(items))
	}
	for i, item := range items {
		assertExample(t, item, reflect.Indirect(values.Index(i)))
	}
}
