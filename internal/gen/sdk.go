package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

type builder struct {
	Service string
	Request string
}

type field struct {
	Name    string
	JSON    string
	Type    string
	Pointer bool
}

type sdkInfo struct {
	clientFields map[string]string
	builders     map[string]builder
	setters      map[string]map[string]string
	structs      map[string][]field
}

func typeString(e ast.Expr) (string, bool) {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name, false
	case *ast.ArrayType:
		s, _ := typeString(t.Elt)
		return "[]" + s, false
	case *ast.StarExpr:
		s, _ := typeString(t.X)
		return s, true
	case *ast.SelectorExpr:
		s, _ := typeString(t.X)
		return s + "." + t.Sel.Name, false
	}
	return "", false
}

func loadSDK(dir string) (*sdkInfo, error) {
	s := &sdkInfo{
		clientFields: map[string]string{},
		builders:     map[string]builder{},
		setters:      map[string]map[string]string{},
		structs:      map[string][]field{},
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Go files in %s", dir)
	}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				s.addTypes(d)
			case *ast.FuncDecl:
				if err := s.addFunc(d); err != nil {
					return nil, err
				}
			}
		}
	}
	return s, nil
}

func (s *sdkInfo) addTypes(d *ast.GenDecl) {
	if d.Tok != token.TYPE {
		return
	}
	for _, spec := range d.Specs {
		ts := spec.(*ast.TypeSpec)
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			continue
		}
		for _, fl := range st.Fields.List {
			if len(fl.Names) == 0 {
				continue
			}
			typ, ptr := typeString(fl.Type)
			if ts.Name.Name == "APIClient" {
				s.clientFields[typ] = fl.Names[0].Name
				continue
			}
			if fl.Tag == nil {
				continue
			}
			tag, err := strconv.Unquote(fl.Tag.Value)
			if err != nil {
				continue
			}
			name := strings.Split(reflect.StructTag(tag).Get("json"), ",")[0]
			if name == "" || name == "-" {
				continue
			}
			s.structs[ts.Name.Name] = append(s.structs[ts.Name.Name], field{Name: fl.Names[0].Name, JSON: name, Type: typ, Pointer: ptr})
		}
	}
}

func (s *sdkInfo) addFunc(d *ast.FuncDecl) error {
	if d.Recv == nil || len(d.Recv.List) != 1 {
		return nil
	}
	recv, ptr := typeString(d.Recv.List[0].Type)
	params := d.Type.Params.List
	if d.Type.Results == nil || len(d.Type.Results.List) != 1 || len(params) != 1 || len(params[0].Names) != 1 {
		return nil
	}
	result, _ := typeString(d.Type.Results.List[0].Type)
	name := d.Name.Name
	switch {
	case ptr && strings.HasSuffix(recv, "Service") && params[0].Names[0].Name == "ctx":
		if b, dup := s.builders[name]; dup {
			return fmt.Errorf("SDK method %s exists on both %s and %s", name, b.Service, recv)
		}
		s.builders[name] = builder{Service: recv, Request: result}
	case !ptr && strings.HasSuffix(recv, "Request") && result == recv:
		typ, _ := typeString(params[0].Type)
		if s.setters[recv] == nil {
			s.setters[recv] = map[string]string{}
		}
		s.setters[recv][name] = typ
	}
	return nil
}

func normalize(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "_", ""))
}

func (s *sdkInfo) setter(request, param string) (string, string, bool) {
	for name, typ := range s.setters[request] {
		if normalize(name) == normalize(param) {
			return name, typ, true
		}
	}
	return "", "", false
}

func isBuiltin(t string) bool {
	switch t {
	case "string", "bool", "int32", "int64", "float32", "float64", "[]string":
		return true
	}
	return false
}

func (s *sdkInfo) bodySetter(request string) (string, string, bool) {
	for name, typ := range s.setters[request] {
		if !isBuiltin(typ) {
			if _, ok := s.structs[typ]; ok {
				return name, typ, true
			}
		}
	}
	return "", "", false
}
