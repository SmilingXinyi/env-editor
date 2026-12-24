package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"env-editor/internal/i18n"
)

func TestMain(m *testing.M) {
	i18n.Set(i18n.EN)
	os.Exit(m.Run())
}

func writeEnv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestKeysCommand(t *testing.T) {
	path := writeEnv(t, "key1=a\nkey2=b\nkey3=\nkey4=d\n")
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"keys", path}, "key1: <exists>\nkey2: <exists>\nkey3: <missing>\nkey4: <exists>\n"},
		{[]string{"keys", "--var", path}, "key1: {{key1_value}}\nkey2: {{key2_value}}\nkey3: \nkey4: {{key4_value}}\n"},
		{[]string{"keys", "--json", path}, "{\n  \"key1\": true,\n  \"key2\": true,\n  \"key3\": false,\n  \"key4\": true\n}\n"},
		{[]string{"keys", "--json", "--var", path}, "{\n  \"key1\": \"{{key1_value}}\",\n  \"key2\": \"{{key2_value}}\",\n  \"key3\": \"\",\n  \"key4\": \"{{key4_value}}\"\n}\n"},
		{[]string{"keys", path, "--var", "--json"}, "{\n  \"key1\": \"{{key1_value}}\",\n  \"key2\": \"{{key2_value}}\",\n  \"key3\": \"\",\n  \"key4\": \"{{key4_value}}\"\n}\n"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		if code := run(c.args, &stdout, &stderr); code != 0 {
			t.Fatalf("%v: exit %d, stderr %q", c.args, code, stderr.String())
		}
		if got := stdout.String(); got != c.want {
			t.Errorf("%v:\ngot  %q\nwant %q", c.args, got, c.want)
		}
	}
}

func TestKeysHelpAndErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"keys", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("help exit %d", code)
	}
	if !strings.Contains(stdout.String(), "--json") || !strings.Contains(stdout.String(), "--var") {
		t.Fatalf("help %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"keys", "--nope"}, &stdout, &stderr); code != 1 {
		t.Fatalf("unknown option exit %d", code)
	}
	if !strings.Contains(stderr.String(), "--nope") {
		t.Fatalf("stderr %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"keys", "a.env", "b.env"}, &stdout, &stderr); code != 1 {
		t.Fatalf("two files exit %d", code)
	}
}

func TestKeysMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.env")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"keys", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q", stdout.String())
	}

	stdout.Reset()
	if code := run([]string{"keys", "--json", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("json exit %d", code)
	}
	if got := stdout.String(); got != "{}\n" {
		t.Fatalf("json %q", got)
	}
}

func TestHelpMentionsKeys(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stdout.String(), "keys") {
		t.Fatalf("help %q", stdout.String())
	}
}
