package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"env-editor/internal/envfile"
	"env-editor/internal/i18n"
	"env-editor/internal/keys"
	"env-editor/internal/tui"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	i18n.Init()
	if len(args) > 0 && args[0] == "keys" {
		return runKeys(args[1:], stdout, stderr)
	}

	path, masked := ".env", false
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			fmt.Fprint(stdout, i18n.Usage.String()+tui.KeyHelp())
			return 0
		case "-m", "--mask":
			masked = true
		default:
			path = arg
		}
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}

	doc, err := envfile.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, i18n.ErrPrefix.String(), err)
		return 1
	}
	if _, err := tea.NewProgram(tui.New(path, doc, masked), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(stderr, i18n.ErrPrefix.String(), err)
		return 1
	}
	return 0
}

func runKeys(args []string, stdout, stderr io.Writer) int {
	path := ".env"
	opt := keys.Options{}
	pathSet := false
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			fmt.Fprint(stdout, i18n.KeysUsage.String())
			return 0
		case "--json":
			opt.JSON = true
		case "--var":
			opt.Var = true
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintln(stderr, i18n.ErrPrefix.String(), i18n.ErrUnknownOption.Fmt(arg))
				return 1
			}
			if pathSet {
				fmt.Fprintln(stderr, i18n.ErrPrefix.String(), i18n.ErrTooManyFiles.String())
				return 1
			}
			path, pathSet = arg, true
		}
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}

	doc, err := envfile.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, i18n.ErrPrefix.String(), err)
		return 1
	}
	if err := keys.Write(stdout, doc, opt); err != nil {
		fmt.Fprintln(stderr, i18n.ErrPrefix.String(), err)
		return 1
	}
	return 0
}
