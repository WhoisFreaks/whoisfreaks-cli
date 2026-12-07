package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type Param struct {
	Name       string
	In         string
	Desc       string
	Setter     string
	GoType     string
	Required   bool
	Pointer    bool
	Date       bool
	HasDefault bool
	Default    interface{}
	Enum       []string
}

type Variant struct {
	OpID       string
	Path       string
	Method     string
	Version    string
	Sample     bool
	Public     bool
	Kind       string
	Service    string
	Builder    string
	BodySetter string
	BodyType   string
	Params     []*Param
}

type CommandSpec struct {
	Short          string `yaml:"short"`
	Arg            string `yaml:"arg"`
	List           string `yaml:"list"`
	DefaultVersion string `yaml:"default_version"`
	Confirm        bool   `yaml:"confirm"`
}

type Command struct {
	CommandSpec
	Key      string
	Path     []string
	Variants []*Variant
}

type Flag struct {
	Name    string
	Var     string
	Param   *Param
	Aliases []string
	Allowed []*Variant
}

type Model struct {
	Groups   map[string]string
	Commands map[string]*Command
	Aliases  map[string][]string
	Order    []string
	errs     []string
}

func versionKey(v string) float64 {
	f, _ := strconv.ParseFloat(v, 64)
	return f
}

func (c *Command) Versions() []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range c.Variants {
		if !v.Sample && !seen[v.Version] {
			seen[v.Version] = true
			out = append(out, v.Version)
		}
	}
	sort.Slice(out, func(i, j int) bool { return versionKey(out[i]) < versionKey(out[j]) })
	return out
}

func (c *Command) Default() string {
	if c.DefaultVersion != "" {
		return c.DefaultVersion
	}
	vs := c.Versions()
	if len(vs) == 0 {
		return ""
	}
	return vs[len(vs)-1]
}

func (c *Command) HasSample() bool {
	for _, v := range c.Variants {
		if v.Sample {
			return true
		}
	}
	return false
}

func (c *Command) Kind() string {
	return c.Variants[0].Kind
}

func (v *Variant) Param(name string) *Param {
	for _, p := range v.Params {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func kebab(s string) string {
	var b strings.Builder
	for i, r := range s {
		switch {
		case r == '_':
			b.WriteByte('-')
		case unicode.IsUpper(r):
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func ident(prefix, s string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '-' || r == '_' || r == '.' }) {
		b.WriteString(upperFirst(w))
	}
	return b.String()
}

var reservedFlags = map[string]bool{
	"api-version": true, "sample": true, "output": true, "file": true, "yes": true,
	"api-key": true, "raw": true, "base-url": true, "help": true, "version": true,
}

func (m *Model) Flags(c *Command) ([]*Flag, error) {
	byName := map[string]*Flag{}
	var order []string
	for _, v := range c.Variants {
		for _, p := range v.Params {
			name := kebab(p.Name)
			f, ok := byName[name]
			if !ok {
				f = &Flag{Name: name, Var: ident("p", p.Name), Param: p}
				byName[name] = f
				order = append(order, name)
			} else if f.Param.Name != p.Name {
				return nil, fmt.Errorf("command %q: parameters %s and %s both become --%s", c.Key, f.Param.Name, p.Name, name)
			} else if f.Param.GoType != p.GoType {
				return nil, fmt.Errorf("command %q: parameter %s is %s in one version and %s in another", c.Key, p.Name, f.Param.GoType, p.GoType)
			}
			f.Allowed = append(f.Allowed, v)
		}
	}
	sort.Strings(order)
	used := map[string]string{}
	var flags []*Flag
	for _, name := range order {
		if reservedFlags[name] {
			return nil, fmt.Errorf("command %q: --%s clashes with a built-in flag", c.Key, name)
		}
		used[name] = name
	}
	for _, name := range order {
		f := byName[name]
		for _, a := range m.Aliases[f.Param.Name] {
			if reservedFlags[a] {
				return nil, fmt.Errorf("command %q: alias --%s clashes with a built-in flag", c.Key, a)
			}
			if other, ok := used[a]; ok {
				return nil, fmt.Errorf("command %q: alias --%s for --%s clashes with --%s", c.Key, a, name, other)
			}
			used[a] = name
			f.Aliases = append(f.Aliases, a)
		}
		flags = append(flags, f)
	}
	return flags, nil
}
