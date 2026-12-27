package linkcontract

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

const protocolVersion = "1"

type declared struct {
	methods  []string
	values   []string
	types    []string
	embedded []string
}

func Document(sources ...fs.FS) ([]byte, error) {
	found, err := readSources(sources)
	if err != nil {
		return nil, err
	}
	registry := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	document := &huma.OpenAPI{
		OpenAPI:    "3.1.0",
		Info:       &huma.Info{Title: "The link between a node and the hub", Version: protocolVersion},
		Components: &huma.Components{Schemas: registry},
		Paths: map[string]*huma.PathItem{
			"/values": {Post: operation(registry, exchange{asks: nothing{}, answers: nothing{}})},
		},
	}
	document.Paths["/values"].Post.RequestBody = body(&huma.Schema{Type: huma.TypeString, Enum: anyOf(found.values)})
	for name, described := range methods {
		item := &huma.PathItem{Post: operation(registry, described.exchange)}
		if described.sunset != "" {
			item.Post.Deprecated = true
			item.Post.Extensions = map[string]any{"x-sunset": described.sunset}
		}
		document.Paths["/"+name] = item
		if described.stream != nil {
			document.Paths["/"+name+"/stream"] = &huma.PathItem{Post: operation(registry, *described.stream)}
		}
	}
	for name, described := range parts {
		document.Paths["/"+name] = &huma.PathItem{Post: operation(registry, described)}
	}
	if err := found.check(registry); err != nil {
		return nil, err
	}
	for _, schema := range registry.Map() {
		if schema.Type == huma.TypeObject && schema.AdditionalProperties == false {
			schema.AdditionalProperties = true
		}
	}
	written, err := json.MarshalIndent(document, "", "  ")
	return append(written, '\n'), err
}

func operation(registry huma.Registry, described exchange) *huma.Operation {
	return &huma.Operation{
		RequestBody: body(registry.Schema(reflect.TypeOf(described.asks), true, "")),
		Responses: map[string]*huma.Response{strconv.Itoa(http.StatusOK): {
			Description: "The answer",
			Content:     body(registry.Schema(reflect.TypeOf(described.answers), true, "")).Content,
		}},
	}
}

func body(schema *huma.Schema) *huma.RequestBody {
	return &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{"application/json": {Schema: schema}}}
}

func anyOf(values []string) []any {
	listed := make([]any, 0, len(values))
	for _, value := range values {
		listed = append(listed, value)
	}
	return listed
}

func (d *declared) check(registry huma.Registry) error {
	var problems []error
	for _, name := range d.methods {
		if _, isDescribed := methods[name]; !isDescribed {
			problems = append(problems, fmt.Errorf("the method %s is missing in linkcontract/methods.go", name))
		}
	}
	for _, name := range d.types {
		if _, isDescribed := registry.Map()[name]; !isDescribed && !slices.Contains(d.embedded, name) {
			problems = append(problems, fmt.Errorf("no method in linkcontract/methods.go carries the type %s", name))
		}
	}
	return errors.Join(problems...)
}

func readSources(sources []fs.FS) (declared, error) {
	var found declared
	values := map[string]bool{}
	for _, source := range sources {
		names, err := fs.Glob(source, "*.go")
		if err != nil {
			return found, fmt.Errorf("list the files of the link: %w", err)
		}
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			content, err := fs.ReadFile(source, name)
			if err != nil {
				return found, fmt.Errorf("read the link: %w", err)
			}
			file, err := parser.ParseFile(token.NewFileSet(), name, content, parser.SkipObjectResolution)
			if err != nil {
				return found, fmt.Errorf("read the link: %w", err)
			}
			ast.Inspect(file, func(node ast.Node) bool {
				switch declaration := node.(type) {
				case *ast.ValueSpec:
					found.addValues(declaration, values)
				case *ast.TypeSpec:
					found.addType(declaration)
				}
				return true
			})
		}
	}
	found.values = slices.Sorted(maps.Keys(values))
	return found, nil
}

func (d *declared) addValues(declaration *ast.ValueSpec, values map[string]bool) {
	for index, name := range declaration.Names {
		if index >= len(declaration.Values) || !name.IsExported() {
			continue
		}
		literal, isLiteral := declaration.Values[index].(*ast.BasicLit)
		if !isLiteral || literal.Kind != token.STRING {
			continue
		}
		value := constant.StringVal(constant.MakeFromLiteral(literal.Value, token.STRING, 0))
		if strings.HasPrefix(name.Name, "Method") {
			d.methods = append(d.methods, value)
			continue
		}
		values[value] = true
	}
}

func (d *declared) addType(declaration *ast.TypeSpec) {
	structure, isStructure := declaration.Type.(*ast.StructType)
	if !isStructure || !declaration.Name.IsExported() {
		return
	}
	isSent := false
	for _, field := range structure.Fields.List {
		if embedded, isNamed := field.Type.(*ast.Ident); isNamed && len(field.Names) == 0 {
			d.embedded = append(d.embedded, embedded.Name)
		}
		isSent = isSent || field.Tag != nil && strings.Contains(field.Tag.Value, "json:")
	}
	if isSent {
		d.types = append(d.types, declaration.Name.Name)
	}
}
