package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// CIScope selects where a Secret or Variable lives: a Repository (-R owner/name) or an Owner (-o).
type CIScope struct{ Repo, Owner string }

// path builds the API path prefix for the scope; an Owner that is not an Organization is the
// signed-in user's personal scope.
func (sc CIScope) path(ctx context.Context, s *Session) (string, error) {
	switch {
	case sc.Repo != "" && sc.Owner != "":
		return "", errors.New("use either --repo or --owner, not both")
	case sc.Repo != "":
		o, n, err := SplitRepo(sc.Repo)
		if err != nil {
			return "", err
		}
		return "/repos/" + url.PathEscape(o) + "/" + url.PathEscape(n), nil
	case sc.Owner != "":
		var tmp map[string]any
		if err := s.Client.Do(ctx, "GET", "/orgs/"+url.PathEscape(sc.Owner), nil, &tmp); err == nil {
			return "/orgs/" + url.PathEscape(sc.Owner), nil
		}
		return "/user", nil
	}
	return "", errors.New("give a scope: --repo owner/name or --owner NAME")
}

// ReadSecretValue reads a value from a file, else from piped stdin. A value is never taken from
// argv (shell history); an interactive terminal is refused because the value would be echoed.
func ReadSecretValue(file string, stdin io.Reader) (string, error) {
	var b []byte
	var err error
	switch {
	case file != "":
		b, err = os.ReadFile(file)
	default:
		if f, ok := stdin.(*os.File); ok {
			if fi, e := f.Stat(); e == nil && fi.Mode()&os.ModeCharDevice != 0 {
				return "", errors.New("no value: pipe it on stdin or use --file (a value flag is deliberately not offered)")
			}
		}
		b, err = io.ReadAll(io.LimitReader(stdin, 64<<10+1))
	}
	if err != nil {
		return "", err
	}
	v := strings.TrimRight(string(b), "\r\n")
	if v == "" {
		return "", errors.New("the value is empty")
	}
	return v, nil
}

// CIEntry is a Secret or Variable listing row.
type CIEntry struct {
	Name      string    `json:"name"`
	Scope     string    `json:"scope"`
	Inherited bool      `json:"inherited"`
	Overrides bool      `json:"overrides"`
	UpdatedAt time.Time `json:"updated_at"`
	Value     *string   `json:"value"`
}

// SecretSet creates or overwrites a Secret.
func SecretSet(ctx context.Context, host string, sc CIScope, name, value string, w io.Writer) error {
	s, err := Connect(host, true)
	if err != nil {
		return err
	}
	p, err := sc.path(ctx, s)
	if err != nil {
		return err
	}
	var out struct {
		Warnings []string `json:"warnings"`
	}
	if err := s.Client.Do(ctx, "PUT", p+"/secrets/"+url.PathEscape(name), map[string]string{"value": value}, &out); err != nil {
		return err
	}
	fmt.Fprintf(w, "Secret %s saved\n", name)
	for _, x := range out.Warnings {
		if x == "too_short_to_mask" {
			fmt.Fprintln(w, "warning: the value is shorter than 4 bytes and will not be masked in logs")
		}
	}
	return nil
}

// SecretList lists Secret names.
func SecretList(ctx context.Context, host string, sc CIScope, w io.Writer, o output.Options) error {
	return ciList(ctx, host, sc, "secrets", w, o)
}

// SecretDelete removes a Secret.
func SecretDelete(ctx context.Context, host string, sc CIScope, name string, w io.Writer) error {
	return ciDelete(ctx, host, sc, "secrets", name, "Secret", w)
}

// VarSet creates or overwrites a Variable.
func VarSet(ctx context.Context, host string, sc CIScope, name, value string, w io.Writer) error {
	s, err := Connect(host, true)
	if err != nil {
		return err
	}
	p, err := sc.path(ctx, s)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "PUT", p+"/variables/"+url.PathEscape(name), map[string]string{"value": value}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Variable %s saved\n", name)
	return nil
}

// VarGet prints one Variable's value.
func VarGet(ctx context.Context, host string, sc CIScope, name string, w io.Writer, o output.Options) error {
	s, err := Connect(host, true)
	if err != nil {
		return err
	}
	p, err := sc.path(ctx, s)
	if err != nil {
		return err
	}
	var v struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if err := s.Client.Do(ctx, "GET", p+"/variables/"+url.PathEscape(name), nil, &v); err != nil {
		return err
	}
	return output.Print(w, o, v, func(w io.Writer) { fmt.Fprintln(w, v.Value) })
}

// VarList lists Variables with values.
func VarList(ctx context.Context, host string, sc CIScope, w io.Writer, o output.Options) error {
	return ciList(ctx, host, sc, "variables", w, o)
}

// VarDelete removes a Variable.
func VarDelete(ctx context.Context, host string, sc CIScope, name string, w io.Writer) error {
	return ciDelete(ctx, host, sc, "variables", name, "Variable", w)
}

func ciList(ctx context.Context, host string, sc CIScope, kind string, w io.Writer, o output.Options) error {
	s, err := Connect(host, true)
	if err != nil {
		return err
	}
	p, err := sc.path(ctx, s)
	if err != nil {
		return err
	}
	var raw map[string][]CIEntry
	if err := s.Client.Do(ctx, "GET", p+"/"+kind, nil, &raw); err != nil {
		return err
	}
	rows := raw[kind]
	return output.Print(w, o, rows, func(w io.Writer) {
		if len(rows) == 0 {
			fmt.Fprintf(w, "No %s\n", kind)
			return
		}
		for _, r := range rows {
			note := r.Scope
			if r.Inherited {
				note += ", inherited"
			}
			if r.Overrides {
				note += ", overrides owner"
			}
			if r.Value != nil {
				fmt.Fprintf(w, "%s\t%s\t(%s)\n", r.Name, *r.Value, note)
			} else {
				fmt.Fprintf(w, "%s\t(%s)\n", r.Name, note)
			}
		}
	})
}

func ciDelete(ctx context.Context, host string, sc CIScope, kind, name, noun string, w io.Writer) error {
	s, err := Connect(host, true)
	if err != nil {
		return err
	}
	p, err := sc.path(ctx, s)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", p+"/"+kind+"/"+url.PathEscape(name), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s %s deleted\n", noun, name)
	return nil
}
