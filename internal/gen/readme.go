package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

const (
	readmeStart = "<!-- commands:start -->"
	readmeEnd   = "<!-- commands:end -->"
)

func readme(m *Model) string {
	var tops []string
	byTop := map[string][]*Command{}
	for _, k := range m.Order {
		c, ok := m.Commands[k]
		if !ok {
			continue
		}
		g := c.Path[0]
		if _, seen := byTop[g]; !seen {
			tops = append(tops, g)
		}
		byTop[g] = append(byTop[g], c)
	}
	var b strings.Builder
	for i, g := range tops {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "### %s\n\n", g)
		if d := m.Groups[g]; d != "" {
			fmt.Fprintf(&b, "%s.\n\n", d)
		}
		b.WriteString("| Command | What it does | Endpoints | API key |\n|---|---|---|---|\n")
		for _, c := range byTop[g] {
			fmt.Fprintf(&b, "| `wf %s` | %s | %s | %s |\n", c.Key, cell(c.Short), endpoints(c), keyNeeded(c))
		}
	}
	return b.String()
}

func cell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

func endpoints(c *Command) string {
	vs := append([]*Variant(nil), c.Variants...)
	sort.SliceStable(vs, func(i, j int) bool {
		if vs[i].Sample != vs[j].Sample {
			return !vs[i].Sample
		}
		return versionKey(vs[i].Version) < versionKey(vs[j].Version)
	})
	multi := len(c.Versions()) > 1
	def := c.Default()
	parts := make([]string, 0, len(vs))
	for _, v := range vs {
		s := fmt.Sprintf("`%s %s`", strings.ToUpper(v.Method), v.Path)
		switch {
		case v.Sample:
			s += " with `--sample`"
		case multi && v.Version == def:
			s += " (default)"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, "<br>")
}

func keyNeeded(c *Command) string {
	public, sampleSplit := 0, true
	for _, v := range c.Variants {
		if v.Public {
			public++
		}
		if v.Public != v.Sample {
			sampleSplit = false
		}
	}
	switch {
	case public == len(c.Variants):
		return "No"
	case public == 0:
		return "Yes"
	case sampleSplit:
		return "Yes, not with `--sample`"
	default:
		return "Depends on `--api-version`"
	}
}

func spliceReadme(doc, table string) (string, error) {
	i := strings.Index(doc, readmeStart)
	j := strings.Index(doc, readmeEnd)
	if i < 0 || j < i {
		return "", fmt.Errorf("README.md needs %s and %s markers around the command reference", readmeStart, readmeEnd)
	}
	return doc[:i+len(readmeStart)] + "\n" + table + doc[j:], nil
}

func writeReadme(path, table string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, err := spliceReadme(string(b), table)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(out), 0o644)
}
