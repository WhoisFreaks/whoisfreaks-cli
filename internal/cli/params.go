package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type Variant struct {
	Version string
	Sample  bool
}

func pickVariant(cmd *cobra.Command, versions []string, def string, hasSample bool) (Variant, error) {
	v := Variant{Version: def}
	fl := cmd.Flags()
	if len(versions) > 1 {
		s, _ := fl.GetString("api-version")
		s = strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V")
		found := false
		for _, x := range versions {
			if x == s {
				found = true
			}
		}
		if !found {
			return v, usagef(fmt.Sprintf("--api-version must be one of %s", strings.Join(versions, ", ")))
		}
		v.Version = s
	}
	if hasSample {
		v.Sample, _ = fl.GetBool("sample")
	}
	return v, nil
}

func hasVariant(list []Variant, v Variant) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func checkFlags(cmd *cobra.Command, v Variant, allowed map[string][]Variant) error {
	names := make([]string, 0, len(allowed))
	for n := range allowed {
		names = append(names, n)
	}
	sort.Strings(names)
	fl := cmd.Flags()
	for _, n := range names {
		list := allowed[n]
		if !fl.Changed(n) || hasVariant(list, v) {
			continue
		}
		if v.Sample && hasVariant(list, Variant{Version: v.Version}) {
			return usagef(fmt.Sprintf("--%s cannot be used with --sample", n))
		}
		if !v.Sample && hasVariant(list, Variant{Version: v.Version, Sample: true}) {
			return usagef(fmt.Sprintf("--%s can only be used with --sample", n))
		}
		var versions []string
		for _, x := range list {
			if !x.Sample {
				versions = append(versions, x.Version)
			}
		}
		return usagef(fmt.Sprintf("--%s is not supported with --api-version %s (supported: %s)", n, v.Version, strings.Join(versions, ", ")))
	}
	return nil
}

func checkDate(flag, v string) error {
	if _, err := time.Parse("2006-01-02", v); err != nil {
		return usagef(fmt.Sprintf("--%s must be a date in yyyy-MM-dd format, got %q", flag, v))
	}
	return nil
}

func readLines(r io.Reader) ([]string, error) {
	var out []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" {
			out = append(out, s)
		}
	}
	return out, sc.Err()
}

func readList(cmd *cobra.Command, vals []string, file string, args []string, stdin io.Reader) ([]string, error) {
	var out []string
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			out = append(out, s)
		}
	}
	if file != "" {
		f, err := os.Open(file)
		if err != nil {
			return nil, usagef(err.Error())
		}
		lines, err := readLines(f)
		f.Close()
		if err != nil {
			return nil, usagef(err.Error())
		}
		out = append(out, lines...)
	}
	for _, a := range args {
		if a == "-" {
			lines, err := readLines(stdin)
			if err != nil {
				return nil, usagef(err.Error())
			}
			out = append(out, lines...)
			continue
		}
		out = append(out, strings.TrimSpace(a))
	}
	return out, nil
}
