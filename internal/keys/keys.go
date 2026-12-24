// Package keys lists the variables in a .env document without printing
// the values themselves.
package keys

import (
	"encoding/json"
	"fmt"
	"io"

	"env-editor/internal/envfile"
)

// Options control the listing format.
type Options struct {
	JSON bool // print a JSON object instead of one line per KEY
	Var  bool // print {{KEY_value}} when the value is set, otherwise leave it empty
}

// Write prints every KEY in file order. Without Var, each line (or JSON
// field) reports whether the value is set. With Var, a set value is
// replaced by {{KEY_value}} and an empty value stays empty.
func Write(w io.Writer, doc *envfile.Doc, opt Options) error {
	entries := doc.Entries()
	if opt.JSON {
		return writeJSON(w, entries, opt.Var)
	}
	return writeText(w, entries, opt.Var)
}

func writeText(w io.Writer, entries []*envfile.Item, asVar bool) error {
	for _, it := range entries {
		if _, err := fmt.Fprintf(w, "%s: %s\n", it.Key, textValue(it, asVar)); err != nil {
			return err
		}
	}
	return nil
}

func textValue(it *envfile.Item, asVar bool) string {
	if asVar {
		return varRef(it)
	}
	if it.Value != "" {
		return "<exists>"
	}
	return "<missing>"
}

func varRef(it *envfile.Item) string {
	if it.Value == "" {
		return ""
	}
	return "{{" + it.Key + "_value}}"
}

func writeJSON(w io.Writer, entries []*envfile.Item, asVar bool) error {
	if _, err := io.WriteString(w, "{"); err != nil {
		return err
	}
	if len(entries) == 0 {
		_, err := io.WriteString(w, "}\n")
		return err
	}
	if _, err := io.WriteString(w, "\n"); err != nil {
		return err
	}
	for i, it := range entries {
		key, err := json.Marshal(it.Key)
		if err != nil {
			return err
		}
		var value []byte
		if asVar {
			value, err = json.Marshal(varRef(it))
		} else {
			value, err = json.Marshal(it.Value != "")
		}
		if err != nil {
			return err
		}
		comma := ","
		if i == len(entries)-1 {
			comma = ""
		}
		if _, err := fmt.Fprintf(w, "  %s: %s%s\n", key, value, comma); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "}\n")
	return err
}
