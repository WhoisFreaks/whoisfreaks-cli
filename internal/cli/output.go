package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/WhoisFreaks/whoisfreaks-go"
)

var apiKeyPattern = regexp.MustCompile(`(apiKey=)[^&\s"']*`)

func redact(s string) string {
	return apiKeyPattern.ReplaceAllString(s, "${1}REDACTED")
}

func withNewline(b []byte) []byte {
	if len(b) > 0 && b[len(b)-1] != '\n' {
		return append(b, '\n')
	}
	return b
}

func prettyJSON(b []byte) ([]byte, bool) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, bytes.TrimSpace(b), "", "    "); err != nil {
		return nil, false
	}
	buf.WriteByte('\n')
	return buf.Bytes(), true
}

func (e *Env) fail(err error) error {
	w := e.Stderr
	if e.Legacy {
		w = e.Stdout
	}
	var apiErr *whoisfreaks.GenericOpenAPIError
	if errors.As(err, &apiErr) && len(apiErr.Body()) > 0 {
		body := apiErr.Body()
		if p, ok := prettyJSON(body); ok {
			w.Write(p)
		} else {
			w.Write(withNewline(body))
		}
	} else {
		fmt.Fprintln(w, redact(err.Error()))
	}
	if e.Legacy {
		return nil
	}
	return RuntimeError{Err: errors.New(redact(err.Error()))}
}

func closeBody(body io.ReadCloser) {
	if body != nil {
		body.Close()
	}
}

func (e *Env) Print(body io.ReadCloser, resp *http.Response, err error) error {
	if err != nil {
		closeBody(body)
		return e.fail(err)
	}
	defer closeBody(body)
	b, err := io.ReadAll(body)
	if err != nil {
		return e.fail(err)
	}
	if e.Raw {
		e.Stdout.Write(b)
		return nil
	}
	if resp != nil && strings.Contains(resp.Header.Get("Content-Type"), "json") {
		if p, ok := prettyJSON(b); ok {
			e.Stdout.Write(p)
			return nil
		}
	}
	e.Stdout.Write(withNewline(b))
	return nil
}

func (e *Env) Stream(body io.ReadCloser, resp *http.Response, err error) error {
	if err != nil {
		closeBody(body)
		return e.fail(err)
	}
	defer closeBody(body)
	if _, err := io.Copy(e.Stdout, body); err != nil {
		return e.fail(err)
	}
	return nil
}

func responseFileName(resp *http.Response) string {
	if resp == nil {
		return ""
	}
	_, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	if err != nil {
		return ""
	}
	name := filepath.Base(strings.ReplaceAll(params["filename"], "\\", "/"))
	if name == "." || name == ".." || name == "/" || name == "" {
		return ""
	}
	return name
}

func (e *Env) Download(body io.ReadCloser, resp *http.Response, err error, out, fallback string) error {
	if err != nil {
		closeBody(body)
		return e.fail(err)
	}
	defer closeBody(body)
	if out == "-" {
		if _, err := io.Copy(e.Stdout, body); err != nil {
			return e.fail(err)
		}
		return nil
	}
	name := out
	if name == "" {
		name = responseFileName(resp)
		if name == "" {
			name = fallback
		}
		if _, err := os.Stat(name); err == nil {
			return e.fail(fmt.Errorf("%s already exists; use -o %s to overwrite it", name, name))
		}
	}
	part := name + ".part"
	f, err := os.Create(part)
	if err != nil {
		return e.fail(err)
	}
	_, err = io.Copy(f, e.progress(body))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return e.fail(fmt.Errorf("download incomplete, partial file left at %s: %w", part, err))
	}
	if err := os.Rename(part, name); err != nil {
		return e.fail(err)
	}
	if e.isTerminal() {
		fmt.Fprintf(e.Stderr, "saved %s\n", name)
	}
	return nil
}

func (e *Env) isTerminal() bool {
	f, ok := e.Stderr.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

type progressReader struct {
	r    io.Reader
	w    io.Writer
	n    int64
	last time.Time
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.n += int64(n)
	if time.Since(p.last) >= time.Second || err == io.EOF {
		p.last = time.Now()
		fmt.Fprintf(p.w, "\r%.1f MB", float64(p.n)/1e6)
		if err == io.EOF {
			fmt.Fprintln(p.w)
		}
	}
	return n, err
}

func (e *Env) progress(r io.Reader) io.Reader {
	if !e.isTerminal() {
		return r
	}
	return &progressReader{r: r, w: e.Stderr, last: time.Now()}
}
