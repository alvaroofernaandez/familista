// Package tokens loads the DTCG token file and compiles it to plain CSS custom properties.
package tokens

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Obj is a JSON object that remembers key order. Like JavaScript, integer-like keys
// ("50", "100"...) come first in ascending order, then the rest in file order; the
// generated CSS order depends on it.
type Obj struct {
	Keys []string
	M    map[string]any
}

func (o *Obj) Get(k string) (any, bool) { v, ok := o.M[k]; return v, ok }

func (o *Obj) Obj(k string) *Obj { v, _ := o.M[k].(*Obj); return v }

// Leaf is a token: an object holding $value, with its path and inherited $type.
type Leaf struct {
	Path  []string
	Value any
	Type  string
}

// Tokens is the parsed tokens.json.
type Tokens struct{ Root *Obj }

// Pair is a declared foreground/background contrast requirement.
type Pair struct{ FG, BG, Kind string }

func isIndexKey(k string) (uint64, bool) {
	n, err := strconv.ParseUint(k, 10, 32)
	if err != nil || n == 1<<32-1 || strconv.FormatUint(n, 10) != k {
		return 0, false
	}
	return n, true
}

func parseValue(dec *json.Decoder) (any, error) {
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	d, ok := t.(json.Delim)
	if !ok {
		return t, nil
	}
	if d == '[' {
		arr := []any{}
		for dec.More() {
			v, err := parseValue(dec)
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		_, err := dec.Token()
		return arr, err
	}
	o := &Obj{M: map[string]any{}}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, err
		}
		k := kt.(string)
		v, err := parseValue(dec)
		if err != nil {
			return nil, err
		}
		if _, dup := o.M[k]; !dup {
			o.Keys = append(o.Keys, k)
		}
		o.M[k] = v
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	sort.SliceStable(o.Keys, func(i, j int) bool {
		a, aok := isIndexKey(o.Keys[i])
		b, bok := isIndexKey(o.Keys[j])
		if aok && bok {
			return a < b
		}
		return aok && !bok
	})
	return o, nil
}

// Parse reads DTCG JSON preserving key order.
func Parse(r io.Reader) (*Tokens, error) {
	dec := json.NewDecoder(r)
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	o, ok := v.(*Obj)
	if !ok {
		return nil, fmt.Errorf("tokens: root is not an object")
	}
	return &Tokens{Root: o}, nil
}

// Root returns the repository root (the directory holding go.mod), searching upwards from the working directory.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above working directory")
		}
		dir = parent
	}
}

// Load reads brand/tokens/tokens.json from the repository root.
func Load() (*Tokens, string, error) {
	root, err := Root()
	if err != nil {
		return nil, "", err
	}
	f, err := os.Open(filepath.Join(root, "brand/tokens/tokens.json"))
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	t, err := Parse(f)
	return t, root, err
}

// Leaves returns every token leaf in document order.
func (t *Tokens) Leaves() []Leaf {
	var out []Leaf
	var walk func(n *Obj, path []string, typ string)
	walk = func(n *Obj, path []string, typ string) {
		for _, key := range n.Keys {
			if strings.HasPrefix(key, "$") {
				continue
			}
			child, ok := n.M[key].(*Obj)
			if !ok {
				continue
			}
			ct := typ
			if s, ok := child.M["$type"].(string); ok {
				ct = s
			}
			p := append(append([]string{}, path...), key)
			if v, ok := child.M["$value"]; ok {
				out = append(out, Leaf{Path: p, Value: v, Type: ct})
			} else {
				walk(child, p, ct)
			}
		}
	}
	walk(t.Root, nil, "")
	return out
}

// Lookup returns the node at path, or nil.
func (t *Tokens) Lookup(path []string) *Obj {
	n := t.Root
	for _, k := range path {
		if n = n.Obj(k); n == nil {
			return nil
		}
	}
	return n
}

// Accents lists accent names in file order; the first is the default.
func (t *Tokens) Accents() []string { return t.Root.Obj("accent").visibleKeys() }

func (o *Obj) visibleKeys() []string {
	var ks []string
	for _, k := range o.Keys {
		if !strings.HasPrefix(k, "$") {
			ks = append(ks, k)
		}
	}
	return ks
}

// VisibleKeys returns the non-$ keys of the node at path.
func (t *Tokens) VisibleKeys(path ...string) []string { return t.Lookup(path).visibleKeys() }

func familista(t *Tokens) *Obj {
	return t.Root.Obj("$extensions").Obj("familista")
}

// Pairs returns the declared contrast pairs.
func (t *Tokens) Pairs() []Pair {
	arr, _ := familista(t).M["pairs"].([]any)
	var out []Pair
	for _, a := range arr {
		p := a.([]any)
		out = append(out, Pair{p[0].(string), p[1].(string), p[2].(string)})
	}
	return out
}

// Thresholds returns kind -> minimum ratio for "normal" or "more" contrast.
func (t *Tokens) Thresholds(mode string) map[string]float64 {
	out := map[string]float64{}
	o := familista(t).Obj("thresholds").Obj(mode)
	for k, v := range o.M {
		f, _ := strconv.ParseFloat(string(v.(json.Number)), 64)
		out[k] = f
	}
	return out
}

func scalarString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		f, _ := strconv.ParseFloat(string(x), 64)
		return strconv.FormatFloat(f, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return fmt.Sprint(v)
}

// Hex resolves the colour token at path to its literal value, following {a.b.c}
// references (theme.dark.bg -> color.tinta.950 -> "#081431").
func (t *Tokens) Hex(path ...string) (string, error) {
	for range 8 {
		n := t.Lookup(path)
		if n == nil {
			return "", fmt.Errorf("tokens: no token %s", strings.Join(path, "."))
		}
		s, ok := n.M["$value"].(string)
		if !ok {
			return "", fmt.Errorf("tokens: %s has no string value", strings.Join(path, "."))
		}
		if len(s) > 2 && s[0] == '{' && s[len(s)-1] == '}' {
			path = strings.Split(s[1:len(s)-1], ".")
			continue
		}
		return strings.ToUpper(s), nil
	}
	return "", fmt.Errorf("tokens: reference loop at %s", strings.Join(path, "."))
}
