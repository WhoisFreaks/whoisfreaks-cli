package main

import (
	"bytes"
	"fmt"
	"go/format"
	"sort"
	"strconv"
	"strings"
)

type emitter struct {
	b         bytes.Buffer
	usesPflag bool
	usesSDK   bool
}

func (e *emitter) p(format string, args ...interface{}) {
	fmt.Fprintf(&e.b, format, args...)
	e.b.WriteByte('\n')
}

func goLiteral(goType string, v interface{}) string {
	switch goType {
	case "string":
		return strconv.Quote(fmt.Sprint(v))
	case "bool":
		return fmt.Sprint(v == true || v == "true")
	case "int32", "int64":
		return fmt.Sprint(v)
	}
	return ""
}

func flagFunc(goType string) string {
	switch goType {
	case "string":
		return "StringVar"
	case "bool":
		return "BoolVar"
	case "int32":
		return "Int32Var"
	case "int64":
		return "Int64Var"
	case "[]string":
		return "StringSliceVar"
	}
	return ""
}

func zero(goType string) string {
	switch goType {
	case "string":
		return `""`
	case "bool":
		return "false"
	case "int32", "int64":
		return "0"
	case "[]string":
		return "nil"
	}
	return ""
}

func variantLit(v *Variant) string {
	if v.Sample {
		return fmt.Sprintf("Variant{Version: %q, Sample: true}", v.Version)
	}
	return fmt.Sprintf("Variant{Version: %q}", v.Version)
}

func (m *Model) flagHelp(c *Command, f *Flag) string {
	h := f.Param.Desc
	if len(f.Param.Enum) > 0 {
		h += " [" + strings.Join(f.Param.Enum, "|") + "]"
	}
	if len(f.Allowed) < len(c.Variants) {
		var versions []string
		inSample, inFull := false, false
		for _, v := range f.Allowed {
			if v.Sample {
				inSample = true
			} else {
				inFull = true
				versions = append(versions, v.Version)
			}
		}
		if len(c.Versions()) > 1 && len(versions) < len(c.Versions()) {
			h += " (api-version " + strings.Join(versions, ", ") + ")"
		}
		if c.HasSample() && inFull && !inSample {
			h += " (not with --sample)"
		}
		if inSample && !inFull {
			h += " (only with --sample)"
		}
	}
	if len(f.Aliases) > 0 {
		h += " (alias --" + strings.Join(f.Aliases, ", --") + ")"
	}
	var reqIn []*Variant
	for _, v := range f.Allowed {
		if p := v.Param(f.Param.Name); p.Required && !p.HasDefault {
			reqIn = append(reqIn, v)
		}
	}
	switch {
	case len(reqIn) == 0:
	case len(reqIn) == len(c.Variants):
		h += " (required)"
	case c.HasSample() && len(c.Versions()) == 1:
		h = strings.Replace(h, " (not with --sample)", "", 1) + " (required without --sample)"
	default:
		var vs []string
		for _, v := range reqIn {
			vs = append(vs, v.Version)
		}
		h += " (required with api-version " + strings.Join(vs, ", ") + ")"
	}
	return strings.TrimSpace(h)
}

func flagDefault(c *Command, f *Flag) string {
	var def interface{}
	found := false
	for _, v := range f.Allowed {
		p := v.Param(f.Param.Name)
		if !p.HasDefault {
			continue
		}
		if found && fmt.Sprint(def) != fmt.Sprint(p.Default) {
			return zero(f.Param.GoType)
		}
		def, found = p.Default, true
	}
	if !found || f.Param.GoType == "[]string" {
		return zero(f.Param.GoType)
	}
	return goLiteral(f.Param.GoType, def)
}

func fallbackBase(c *Command) string {
	var words []string
	for _, w := range c.Path {
		if w != "db" && w != "download" {
			words = append(words, w)
		}
	}
	return strings.Join(words, "-")
}

func emit(m *Model) ([]byte, error) {
	e := &emitter{}
	keys := make([]string, 0, len(m.Commands))
	for k := range m.Commands {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var body emitter
	for _, k := range keys {
		if err := m.emitCommand(&body, m.Commands[k]); err != nil {
			return nil, err
		}
	}
	e.usesPflag, e.usesSDK = body.usesPflag, body.usesSDK
	e.p("package cli")
	e.p("import (")
	e.p(`"github.com/spf13/cobra"`)
	if e.usesPflag {
		e.p(`"github.com/spf13/pflag"`)
	}
	if e.usesSDK {
		e.p(`"github.com/WhoisFreaks/whoisfreaks-go"`)
	}
	e.p(")")
	m.emitTree(e, keys)
	e.b.Write(body.b.Bytes())
	src, err := format.Source(e.b.Bytes())
	if err != nil {
		return e.b.Bytes(), fmt.Errorf("generated code does not parse: %w", err)
	}
	return src, nil
}

func (m *Model) emitTree(e *emitter, keys []string) {
	groups := make([]string, 0, len(m.Groups))
	for g := range m.Groups {
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool {
		di, dj := strings.Count(groups[i], " "), strings.Count(groups[j], " ")
		if di != dj {
			return di < dj
		}
		return groups[i] < groups[j]
	})
	e.p("func addGenerated(root *cobra.Command, e *Env) {")
	e.p("nodes := map[string]*cobra.Command{\"\": root}")
	e.p("group := func(key, parent, use, short string) {")
	e.p("c := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}")
	e.p("nodes[parent].AddCommand(c)")
	e.p("nodes[key] = c")
	e.p("}")
	for _, g := range groups {
		words := strings.Fields(g)
		e.p("group(%q, %q, %q, %q)", g, strings.Join(words[:len(words)-1], " "), words[len(words)-1], m.Groups[g])
	}
	for _, k := range keys {
		c := m.Commands[k]
		e.p("nodes[%q].AddCommand(%s(e))", strings.Join(c.Path[:len(c.Path)-1], " "), ident("cmd", k))
	}
	e.p("}")
}

func (m *Model) emitCommand(e *emitter, c *Command) error {
	flags, err := m.Flags(c)
	if err != nil {
		return err
	}
	byParam := map[string]*Flag{}
	for _, f := range flags {
		byParam[f.Param.Name] = f
	}
	versions := c.Versions()
	multi := len(versions) > 1
	kind := c.Kind()
	e.p("func %s(e *Env) *cobra.Command {", ident("cmd", c.Key))
	e.p("var (")
	e.p("apiVersion string")
	e.p("sample bool")
	e.p("output string")
	e.p("file string")
	e.p("yes bool")
	for _, f := range flags {
		e.p("%s %s", f.Var, f.Param.GoType)
	}
	e.p(")")
	e.p("_, _, _, _, _ = apiVersion, sample, output, file, yes")
	e.p("allowed := map[string][]Variant{")
	for _, f := range flags {
		var lits []string
		for _, v := range f.Allowed {
			lits = append(lits, variantLit(v))
		}
		e.p("%q: {%s},", f.Name, strings.Join(lits, ", "))
	}
	e.p("}")
	use := c.Path[len(c.Path)-1]
	args := "cobra.NoArgs"
	if c.Arg != "" {
		use += " [" + kebab(c.Arg) + "]"
		args = "cobra.MaximumNArgs(1)"
	}
	if c.List != "" {
		use += " [value|-]"
		args = "cobra.MaximumNArgs(1)"
	}
	e.p("c := &cobra.Command{")
	e.p("Use: %q,", use)
	e.p("Short: %q,", c.Short)
	e.p("Args: %s,", args)
	e.p("RunE: func(cmd *cobra.Command, args []string) error {")
	e.p("fl := cmd.Flags()")
	e.p("set := map[string]bool{}")
	e.p("changed := func(n string) bool { return set[n] || fl.Changed(n) }")
	e.p("_ = changed")
	if c.Arg != "" {
		f := byParam[c.Arg]
		e.p("if len(args) == 1 {")
		e.p("if fl.Changed(%q) {", f.Name)
		e.p("return usagef(%q)", fmt.Sprintf("give the %s either as an argument or with --%s, not both", f.Name, f.Name))
		e.p("}")
		e.p("%s = args[0]", f.Var)
		e.p("set[%q] = true", f.Name)
		e.p("}")
	}
	if c.Confirm {
		e.p("if !yes {")
		e.p(`return usagef("this rotates your API key and the current key stops working; re-run with --yes")`)
		e.p("}")
	}
	e.p("v, err := pickVariant(cmd, %#v, %q, %v)", versions, c.Default(), c.HasSample())
	e.p("if err != nil { return err }")
	e.p("if err := checkFlags(cmd, v, allowed); err != nil { return err }")
	e.p("switch v {")
	for _, v := range c.Variants {
		e.p("case %s:", variantLit(v))
		if err := m.emitVariant(e, c, v, byParam, kind); err != nil {
			return err
		}
	}
	e.p("}")
	e.p(`return usagef("unsupported combination of --api-version and --sample")`)
	e.p("},")
	e.p("}")
	e.p("fs := c.Flags()")
	e.p("_ = fs")
	if multi {
		e.p("fs.StringVar(&apiVersion, \"api-version\", %q, %q)", c.Default(), "API version to call ["+strings.Join(versions, "|")+"]")
	}
	if c.HasSample() {
		e.p(`fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")`)
	}
	if kind == "download" {
		e.p(`fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")`)
	}
	if c.List != "" {
		e.p(`fs.StringVar(&file, "file", "", "Read the values from this file, one per line")`)
	}
	if c.Confirm {
		e.p(`fs.BoolVar(&yes, "yes", false, "Confirm the action")`)
	}
	var aliases []string
	for _, f := range flags {
		e.p("fs.%s(&%s, %q, %s, %q)", flagFunc(f.Param.GoType), f.Var, f.Name, flagDefault(c, f), m.flagHelp(c, f))
		for _, a := range f.Aliases {
			aliases = append(aliases, fmt.Sprintf("case %q: return %q", a, f.Name))
		}
	}
	if len(aliases) > 0 {
		e.usesPflag = true
		e.p("fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {")
		e.p("switch name {")
		for _, a := range aliases {
			e.p("%s", a)
		}
		e.p("}")
		e.p("return pflag.NormalizedName(name)")
		e.p("})")
	}
	e.p("return c")
	e.p("}")
	return nil
}

func (m *Model) emitVariant(e *emitter, c *Command, v *Variant, byParam map[string]*Flag, kind string) error {
	for _, p := range v.Params {
		f := byParam[p.Name]
		if p.Required && !p.HasDefault && p.Name != c.List {
			e.p("if !changed(%q) { return usagef(%q) }", f.Name, "--"+f.Name+" is required")
		}
		if p.Date {
			e.p("if changed(%q) {", f.Name)
			e.p("if err := checkDate(%q, %s); err != nil { return err }", f.Name, f.Var)
			e.p("}")
		}
	}
	e.p("r := e.Client().%s.%s(e.Ctx(cmd))", v.Service, v.Builder)
	hasBody := false
	for _, p := range v.Params {
		if p.In == "body" {
			hasBody = true
			continue
		}
		f := byParam[p.Name]
		switch {
		case p.Required && p.HasDefault:
			e.p("if changed(%q) { r = r.%s(%s) } else { r = r.%s(%s) }", f.Name, p.Setter, f.Var, p.Setter, goLiteral(p.GoType, p.Default))
		case p.Required:
			e.p("r = r.%s(%s)", p.Setter, f.Var)
		default:
			e.p("if changed(%q) { r = r.%s(%s) }", f.Name, p.Setter, f.Var)
		}
	}
	if hasBody {
		e.usesSDK = true
		e.p("var body whoisfreaks.%s", v.BodyType)
		for _, p := range v.Params {
			if p.In != "body" {
				continue
			}
			f := byParam[p.Name]
			if p.Name == c.List {
				e.p("items, err := readList(cmd, %s, file, args, e.Stdin)", f.Var)
				e.p("if err != nil { return err }")
				if p.Required {
					e.p("if len(items) == 0 { return usagef(%q) }", "give the values with --"+f.Name+", --file, or - to read them from stdin")
				}
				e.p("if len(items) > 0 { body.%s = items }", p.Setter)
				continue
			}
			if p.Required && !p.HasDefault {
				e.p("if !changed(%q) { return usagef(%q) }", f.Name, "--"+f.Name+" is required")
			}
			if p.Pointer {
				e.p("if changed(%q) { x := %s; body.%s = &x }", f.Name, f.Var, p.Setter)
			} else if p.Required {
				e.p("body.%s = %s", p.Setter, f.Var)
			} else {
				e.p("if changed(%q) { body.%s = %s }", f.Name, p.Setter, f.Var)
			}
		}
		e.p("r = r.%s(body)", v.BodySetter)
	}
	e.p("rb, resp, err := r.ExecuteStream()")
	switch kind {
	case "download":
		base := fallbackBase(c)
		if v.Sample {
			base += "-sample"
		}
		e.p("fb := %q", base)
		if f, ok := byParam["date"]; ok && v.Param("date") != nil {
			e.p("if changed(%q) { fb += \"-\" + %s }", f.Name, f.Var)
		}
		e.p("return e.Download(rb, resp, err, output, fb)")
	case "stream":
		e.p("return e.Stream(rb, resp, err)")
	default:
		e.p("return e.Print(rb, resp, err)")
	}
	return nil
}
