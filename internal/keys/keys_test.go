package keys

import (
	"bytes"
	"strings"
	"testing"

	"env-editor/internal/envfile"
)

func sample() *envfile.Doc {
	return envfile.Parse([]byte("key1=a\nkey2=b\nkey3=\nkey4=d\n# skip=1\n"))
}

func TestTextPresence(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sample(), Options{}); err != nil {
		t.Fatal(err)
	}
	want := "key1: <exists>\nkey2: <exists>\nkey3: <missing>\nkey4: <exists>\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestTextVar(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sample(), Options{Var: true}); err != nil {
		t.Fatal(err)
	}
	want := "key1: {{key1_value}}\nkey2: {{key2_value}}\nkey3: \nkey4: {{key4_value}}\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJSONPresence(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sample(), Options{JSON: true}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"key1\": true,\n  \"key2\": true,\n  \"key3\": false,\n  \"key4\": true\n}\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJSONVar(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sample(), Options{JSON: true, Var: true}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"key1\": \"{{key1_value}}\",\n  \"key2\": \"{{key2_value}}\",\n  \"key3\": \"\",\n  \"key4\": \"{{key4_value}}\"\n}\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEmptyAndQuoted(t *testing.T) {
	doc := envfile.Parse([]byte("A=\"\"\nB=''\nC=\" \"\nD=0\nE=false\n"))
	var buf bytes.Buffer
	if err := Write(&buf, doc, Options{Var: true}); err != nil {
		t.Fatal(err)
	}
	want := "A: \nB: \nC: {{C_value}}\nD: {{D_value}}\nE: {{E_value}}\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEmptyDoc(t *testing.T) {
	doc := envfile.Parse(nil)
	var text, js bytes.Buffer
	if err := Write(&text, doc, Options{}); err != nil {
		t.Fatal(err)
	}
	if text.Len() != 0 {
		t.Fatalf("text %q", text.String())
	}
	if err := Write(&js, doc, Options{JSON: true}); err != nil {
		t.Fatal(err)
	}
	if got := js.String(); got != "{}\n" {
		t.Fatalf("json %q", got)
	}
}

func TestDoesNotPrintSecrets(t *testing.T) {
	doc := envfile.Parse([]byte("SECRET=super-secret-value\n"))
	for _, opt := range []Options{{}, {JSON: true}, {Var: true}, {JSON: true, Var: true}} {
		var buf bytes.Buffer
		if err := Write(&buf, doc, opt); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(buf.String(), "super-secret-value") {
			t.Fatalf("printed the value with %+v: %q", opt, buf.String())
		}
	}
}
