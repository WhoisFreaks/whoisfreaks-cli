package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type opRef struct {
	Command string `yaml:"command"`
	Sample  bool   `yaml:"sample"`
}

func (o *opRef) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		o.Command = n.Value
		return nil
	}
	type plain opRef
	return n.Decode((*plain)(o))
}

type commandsFile struct {
	Groups      map[string]string      `yaml:"groups"`
	Commands    map[string]CommandSpec `yaml:"commands"`
	Operations  map[string]opRef       `yaml:"operations"`
	FlagAliases map[string][]string    `yaml:"flag_aliases"`
}

type spec struct {
	root map[string]interface{}
}

func (s *spec) deref(v interface{}) map[string]interface{} {
	m, _ := v.(map[string]interface{})
	for m != nil {
		ref, ok := m["$ref"].(string)
		if !ok {
			return m
		}
		parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
		var cur interface{} = s.root
		for _, p := range parts {
			cm, _ := cur.(map[string]interface{})
			cur = cm[p]
		}
		m, _ = cur.(map[string]interface{})
	}
	return m
}

var versionRe = regexp.MustCompile(`^/v(\d+(?:\.\d+)?)/`)

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	return s
}

func str(v interface{}) string {
	s, _ := v.(string)
	return s
}

func load(specPath, cmdsPath, sdkDir string) (*Model, error) {
	var cf commandsFile
	b, err := os.ReadFile(cmdsPath)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(b, &cf); err != nil {
		return nil, fmt.Errorf("%s: %w", cmdsPath, err)
	}
	var order struct {
		Commands yaml.Node `yaml:"commands"`
	}
	if err := yaml.Unmarshal(b, &order); err != nil {
		return nil, fmt.Errorf("%s: %w", cmdsPath, err)
	}
	b, err = os.ReadFile(specPath)
	if err != nil {
		return nil, err
	}
	sp := &spec{}
	if err := yaml.Unmarshal(b, &sp.root); err != nil {
		return nil, fmt.Errorf("%s: %w", specPath, err)
	}
	sdk, err := loadSDK(sdkDir)
	if err != nil {
		return nil, err
	}
	m := &Model{Groups: cf.Groups, Commands: map[string]*Command{}, Aliases: cf.FlagAliases}
	if m.Groups == nil {
		m.Groups = map[string]string{}
	}
	for key, cs := range cf.Commands {
		m.Commands[key] = &Command{CommandSpec: cs, Key: key, Path: strings.Fields(key)}
	}
	for i := 0; i+1 < len(order.Commands.Content); i += 2 {
		m.Order = append(m.Order, order.Commands.Content[i].Value)
	}
	seen := map[string]bool{}
	paths, _ := sp.root["paths"].(map[string]interface{})
	pathKeys := make([]string, 0, len(paths))
	for p := range paths {
		pathKeys = append(pathKeys, p)
	}
	sort.Strings(pathKeys)
	for _, path := range pathKeys {
		item, _ := paths[path].(map[string]interface{})
		for key := range item {
			switch key {
			case "get", "post", "summary", "description", "servers":
			case "parameters":
				m.errs = append(m.errs, fmt.Sprintf("path %s has path-level parameters, which the generator does not support", path))
			default:
				m.errs = append(m.errs, fmt.Sprintf("path %s has a %s operation, which the generator does not support", path, strings.ToUpper(key)))
			}
		}
		for _, method := range []string{"get", "post"} {
			op, ok := item[method].(map[string]interface{})
			if !ok {
				continue
			}
			opID := str(op["operationId"])
			seen[opID] = true
			ref, ok := cf.Operations[opID]
			if !ok {
				m.errs = append(m.errs, fmt.Sprintf("operation %s (%s %s) is not in commands.yaml", opID, strings.ToUpper(method), path))
				continue
			}
			v, err := buildVariant(sp, sdk, path, method, op)
			if err != nil {
				m.errs = append(m.errs, err.Error())
				continue
			}
			v.Sample = ref.Sample
			c, ok := m.Commands[ref.Command]
			if !ok {
				m.errs = append(m.errs, fmt.Sprintf("operation %s maps to command %q, which has no entry under commands", opID, ref.Command))
				continue
			}
			c.Variants = append(c.Variants, v)
		}
	}
	for opID := range cf.Operations {
		if !seen[opID] {
			m.errs = append(m.errs, fmt.Sprintf("commands.yaml names operation %s, which is not in the spec", opID))
		}
	}
	return m, nil
}

func buildVariant(sp *spec, sdk *sdkInfo, path, method string, op map[string]interface{}) (*Variant, error) {
	opID := str(op["operationId"])
	vm := versionRe.FindStringSubmatch(path)
	if vm == nil {
		return nil, fmt.Errorf("operation %s: no version in path %s", opID, path)
	}
	v := &Variant{OpID: opID, Path: path, Method: method, Version: vm[1], Kind: "print", Builder: upperFirst(opID)}
	if sec, ok := op["security"]; ok {
		list, _ := sec.([]interface{})
		v.Public = len(list) == 0
	}
	if tags, _ := op["tags"].([]interface{}); len(tags) > 0 && str(tags[0]) == "Databases - Streaming" {
		v.Kind = "stream"
	} else if resp := sp.deref(sp.deref(op["responses"])["200"]); resp != nil {
		if content, _ := resp["content"].(map[string]interface{}); content != nil {
			if _, ok := content["application/octet-stream"]; ok {
				v.Kind = "download"
			}
		}
	}
	b, ok := sdk.builders[v.Builder]
	if !ok {
		return nil, fmt.Errorf("operation %s: SDK has no method %s", opID, v.Builder)
	}
	v.Service, ok = sdk.clientFields[strings.TrimSuffix(b.Service, "Service")]
	if !ok {
		return nil, fmt.Errorf("operation %s: APIClient has no field for %s", opID, b.Service)
	}
	params, _ := op["parameters"].([]interface{})
	for _, raw := range params {
		p := sp.deref(raw)
		if str(p["in"]) != "query" {
			return nil, fmt.Errorf("operation %s: parameter %s is in %s, only query parameters are supported", opID, str(p["name"]), str(p["in"]))
		}
		schema := sp.deref(p["schema"])
		par := &Param{Name: str(p["name"]), In: "query", Required: p["required"] == true}
		par.Desc = firstLine(str(p["description"]))
		if par.Desc == "" {
			par.Desc = firstLine(str(schema["description"]))
		}
		fillSchema(par, schema)
		par.Date = par.Date || par.Name == "date"
		setter, typ, ok := sdk.setter(b.Request, par.Name)
		if !ok {
			return nil, fmt.Errorf("operation %s: SDK request %s has no setter for %s", opID, b.Request, par.Name)
		}
		par.Setter, par.GoType = setter, typ
		v.Params = append(v.Params, par)
	}
	if rb := sp.deref(op["requestBody"]); rb != nil {
		content, _ := rb["content"].(map[string]interface{})
		media := sp.deref(content["application/json"])
		if media == nil {
			return nil, fmt.Errorf("operation %s: request body is not application/json", opID)
		}
		schema := sp.deref(media["schema"])
		setter, typ, ok := sdk.bodySetter(b.Request)
		if !ok {
			return nil, fmt.Errorf("operation %s: SDK request %s has no body setter", opID, b.Request)
		}
		v.BodySetter, v.BodyType = setter, typ
		required := map[string]bool{}
		if rl, _ := schema["required"].([]interface{}); rl != nil {
			for _, r := range rl {
				required[str(r)] = true
			}
		}
		props, _ := schema["properties"].(map[string]interface{})
		names := make([]string, 0, len(props))
		for n := range props {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			ps := sp.deref(props[n])
			par := &Param{Name: n, In: "body", Required: required[n], Desc: firstLine(str(ps["description"]))}
			fillSchema(par, ps)
			found := false
			for _, f := range sdk.structs[typ] {
				if f.JSON == n {
					par.Setter, par.GoType, par.Pointer, found = f.Name, f.Type, f.Pointer, true
				}
			}
			if !found {
				return nil, fmt.Errorf("operation %s: SDK model %s has no field for %s", opID, typ, n)
			}
			v.Params = append(v.Params, par)
		}
	}
	return v, nil
}

func fillSchema(par *Param, schema map[string]interface{}) {
	if d, ok := schema["default"]; ok && d != nil {
		par.HasDefault, par.Default = true, d
	}
	if en, _ := schema["enum"].([]interface{}); en != nil {
		for _, e := range en {
			par.Enum = append(par.Enum, fmt.Sprint(e))
		}
	}
	par.Date = str(schema["format"]) == "date"
}

func check(m *Model) error {
	errs := append([]string{}, m.errs...)
	for key, c := range m.Commands {
		if len(c.Variants) == 0 {
			errs = append(errs, fmt.Sprintf("command %q has no operations", key))
			continue
		}
		if c.Short == "" {
			errs = append(errs, fmt.Sprintf("command %q has no short help", key))
		}
		for i := 1; i < len(c.Path); i++ {
			g := strings.Join(c.Path[:i], " ")
			if _, ok := m.Groups[g]; !ok {
				errs = append(errs, fmt.Sprintf("group %q has no entry under groups", g))
			}
			if _, clash := m.Commands[g]; clash {
				errs = append(errs, fmt.Sprintf("%q is both a command and a group", g))
			}
		}
		keys := map[string]string{}
		for _, v := range c.Variants {
			k := fmt.Sprintf("%s/%v", v.Version, v.Sample)
			if other, dup := keys[k]; dup {
				errs = append(errs, fmt.Sprintf("command %q: %s and %s are both version %s (sample=%v)", key, other, v.OpID, v.Version, v.Sample))
			}
			keys[k] = v.OpID
			if v.Kind != c.Kind() {
				errs = append(errs, fmt.Sprintf("command %q mixes %s and %s operations", key, c.Kind(), v.Kind))
			}
			if v.Sample {
				if !hasNonSample(c, v.Version) {
					errs = append(errs, fmt.Sprintf("command %q: sample %s has no matching full operation at version %s", key, v.OpID, v.Version))
				}
				continue
			}
			if c.Arg != "" && v.Param(c.Arg) == nil {
				errs = append(errs, fmt.Sprintf("command %q: arg %s is not a parameter of %s", key, c.Arg, v.OpID))
			}
			if c.List != "" {
				if p := v.Param(c.List); p == nil || p.GoType != "[]string" || p.In != "body" {
					errs = append(errs, fmt.Sprintf("command %q: list %s is not an array body field of %s", key, c.List, v.OpID))
				}
			}
		}
		if c.Arg != "" && c.List != "" {
			errs = append(errs, fmt.Sprintf("command %q has both arg and list", key))
		}
		if vs := c.Versions(); c.DefaultVersion != "" && !contains(vs, c.DefaultVersion) {
			errs = append(errs, fmt.Sprintf("command %q: default_version %s is not one of %s", key, c.DefaultVersion, strings.Join(vs, ", ")))
		}
		if _, err := m.Flags(c); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for g := range m.Groups {
		used := false
		for key := range m.Commands {
			if strings.HasPrefix(key, g+" ") {
				used = true
			}
		}
		if !used {
			errs = append(errs, fmt.Sprintf("group %q has no commands", g))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	sort.Strings(errs)
	return errors.New(strings.Join(errs, "\n"))
}

func hasNonSample(c *Command, version string) bool {
	for _, v := range c.Variants {
		if !v.Sample && v.Version == version {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func main() {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/WhoisFreaks/whoisfreaks-go").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot find whoisfreaks-go module:", err)
		os.Exit(1)
	}
	sdk := strings.TrimSpace(string(out))
	m, err := load(filepath.Join(sdk, "api", "openapi.yaml"), filepath.Join("internal", "gen", "commands.yaml"), sdk)
	if err == nil {
		err = check(m)
	}
	var src []byte
	if err == nil {
		src, err = emit(m)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join("internal", "cli", "zz_generated.go"), src, 0o644)
	}
	if err == nil {
		err = writeReadme("README.md", readme(m))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
