// Command gen-swift writes the Swift models for the wire contract (ADR 0010). It reads the Go
// files of core/wire and writes one Swift file: the error codes as an enum, and each struct as a
// Codable Swift struct with the same JSON names.
//
// Run from core/:
//
//	go run ./cmd/gen-swift            # write ../apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift
//	go run ./cmd/gen-swift -check     # exit 1 if the file is out of date
//
// The generator fails on any Go type it does not know, so a new kind of field is a deliberate
// change here, not a silent mistake in the Swift.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

const (
	defaultSrc = "wire"
	defaultOut = "../apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift"
)

func main() {
	src := flag.String("src", defaultSrc, "directory of the wire package")
	out := flag.String("out", defaultOut, "Swift file to write")
	check := flag.Bool("check", false, "compare the output with the file; do not write")
	flag.Parse()

	got, err := generate(*src)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen-swift:", err)
		os.Exit(1)
	}
	if *check {
		want, err := os.ReadFile(*out)
		if err != nil || !bytes.Equal(want, got) {
			fmt.Fprintf(os.Stderr, "gen-swift: %s is out of date; run go run ./cmd/gen-swift\n", *out)
			os.Exit(1)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen-swift:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, got, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen-swift:", err)
		os.Exit(1)
	}
}

// model is what the template needs, read from the Go source.
type model struct {
	Codes   []code
	Structs []structModel
}

type code struct {
	Value string // the string the core and the wire carry, also the Swift case name
}

type structModel struct {
	Name   string
	Fields []field
}

type field struct {
	Name string // the JSON name, also the Swift property name
	Type string // the Swift type
}

// generate parses the wire package in dir and returns the Swift file.
func generate(dir string) ([]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	var names []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		names = append(names, n)
	}
	sort.Strings(names) // a fixed order keeps the output the same on every run
	for _, n := range names {
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}

	var m model
	for i, name := range names {
		file := files[i]
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			switch gd.Tok {
			case token.CONST:
				for _, spec := range gd.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, id := range vs.Names {
						if !strings.HasPrefix(id.Name, "Code") || i >= len(vs.Values) {
							continue
						}
						lit, ok := vs.Values[i].(*ast.BasicLit)
						if !ok || lit.Kind != token.STRING {
							return nil, fmt.Errorf("%s: %s must be a string literal", name, id.Name)
						}
						v, err := strconv.Unquote(lit.Value)
						if err != nil {
							return nil, err
						}
						if swiftKeywords[v] {
							return nil, fmt.Errorf("%s: %q is a Swift keyword", id.Name, v)
						}
						m.Codes = append(m.Codes, code{Value: v})
					}
				}
			case token.TYPE:
				for _, spec := range gd.Specs {
					ts := spec.(*ast.TypeSpec)
					st, ok := ts.Type.(*ast.StructType)
					if !ok || !ts.Name.IsExported() {
						continue
					}
					sm, err := structFor(ts.Name.Name, st)
					if err != nil {
						return nil, fmt.Errorf("%s: %w", name, err)
					}
					m.Structs = append(m.Structs, sm)
				}
			}
		}
	}
	if len(m.Codes) == 0 {
		return nil, fmt.Errorf("%s: no Code constants found", dir)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, m); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func structFor(name string, st *ast.StructType) (structModel, error) {
	sm := structModel{Name: name}
	for _, f := range st.Fields.List {
		if len(f.Names) != 1 || f.Tag == nil {
			return sm, fmt.Errorf("%s: every field needs one name and a json tag", name)
		}
		tag, err := strconv.Unquote(f.Tag.Value)
		if err != nil {
			return sm, err
		}
		jsonName := reflect.StructTag(tag).Get("json")
		if jsonName == "" || jsonName == "-" {
			return sm, fmt.Errorf("%s.%s: missing json name", name, f.Names[0].Name)
		}
		if swiftKeywords[jsonName] {
			return sm, fmt.Errorf("%s.%s: %q is a Swift keyword", name, f.Names[0].Name, jsonName)
		}
		swiftType, err := swiftTypeOf(f.Type)
		if err != nil {
			return sm, fmt.Errorf("%s.%s: %w", name, f.Names[0].Name, err)
		}
		sm.Fields = append(sm.Fields, field{Name: jsonName, Type: swiftType})
	}
	return sm, nil
}

// swiftTypeOf maps the Go types the wire contract may use. Anything else is an error.
func swiftTypeOf(e ast.Expr) (string, error) {
	switch t := e.(type) {
	case *ast.Ident:
		switch t.Name {
		case "string":
			return "String", nil
		case "bool":
			return "Bool", nil
		case "int", "int64":
			return "Int64", nil
		case "float64":
			return "Double", nil
		}
		if t.IsExported() {
			return t.Name, nil // another struct in this package
		}
	case *ast.ArrayType:
		if t.Len == nil {
			elem, err := swiftTypeOf(t.Elt)
			if err != nil {
				return "", err
			}
			return "[" + elem + "]", nil
		}
	}
	return "", fmt.Errorf("unsupported type %T", e)
}

// swiftKeywords are names Swift cannot use as an identifier without quoting; the generator refuses
// them rather than quote them.
var swiftKeywords = map[string]bool{
	"associatedtype": true, "class": true, "deinit": true, "enum": true, "extension": true,
	"fileprivate": true, "func": true, "import": true, "init": true, "inout": true, "internal": true,
	"let": true, "open": true, "operator": true, "private": true, "protocol": true, "public": true,
	"static": true, "struct": true, "subscript": true, "typealias": true, "var": true, "break": true,
	"case": true, "continue": true, "default": true, "defer": true, "do": true, "else": true,
	"fallthrough": true, "for": true, "guard": true, "if": true, "in": true, "repeat": true,
	"return": true, "switch": true, "where": true, "while": true, "true": true, "false": true,
	"nil": true, "self": true, "Self": true, "super": true, "throw": true, "throws": true, "try": true,
	"catch": true, "is": true, "as": true, "any": true,
}

var tmpl = template.Must(template.New("models").Parse(`// Code generated by core/cmd/gen-swift from core/wire. DO NOT EDIT.
// Regenerate with: pnpm core:gen

import Foundation

/// Stable error codes (ADR 0010). Switch on these, never on the message.
public enum ReplyCode: String, Codable, CaseIterable, Equatable, Sendable {
{{- range .Codes}}
    case {{.Value}} = "{{.Value}}"
{{- end}}
}
{{range .Structs}}
public struct {{.Name}}: Codable, Equatable, Sendable {
{{- range .Fields}}
    public let {{.Name}}: {{.Type}}
{{- end}}

    public init({{range $i, $f := .Fields}}{{if $i}}, {{end}}{{$f.Name}}: {{$f.Type}}{{end}}) {
{{- range .Fields}}
        self.{{.Name}} = {{.Name}}
{{- end}}
    }
}
{{end}}`))
