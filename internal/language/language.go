// Package language holds the language registry and adapter contract. Adding a
// language means adding an Adapter and a runtime image; the engine is unchanged.
package language

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

type File struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type Diagnostic struct {
	Category    string `json:"category"`
	Severity    string `json:"severity"`
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
	Column      int    `json:"column,omitempty"`
	Message     string `json:"message"`
	Explanation string `json:"explanation"`
}

type Info struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Extension string `json:"extension"`
	EntryFile string `json:"entryFile"`
	Starter   string `json:"starter"`
	CanFormat bool   `json:"canFormat"`
	Image     string `json:"-"`
	MemoryMB  int    `json:"memoryMB"`
}

type Adapter interface {
	Info() Info
	// Prepare adds any files the toolchain needs (for example go.mod).
	Prepare(files []File) []File
	// Compile returns zero or more build/check commands, run in order.
	Compile(files []File) [][]string
	Run() []string
	// Format returns a command that reads source on stdin, or nil.
	Format() []string
	Diagnose(output string, compiling bool) []Diagnostic
}

var registry = []Adapter{goLang{}, python{}, javascript{}, typescript{}}

func All() []Adapter { return registry }

func Get(id string) (Adapter, bool) {
	for _, a := range registry {
		if a.Info().ID == id {
			return a, true
		}
	}
	return nil, false
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]{0,50}(/[A-Za-z0-9_][A-Za-z0-9_-]{0,50}){0,2}\.[a-z]{1,4}$`)

const (
	MaxFiles = 10
	MaxBytes = 64 << 10
)

// Validate rejects path traversal, unexpected extensions and oversized input.
func Validate(a Adapter, files []File) error {
	info := a.Info()
	if len(files) == 0 || len(files) > MaxFiles {
		return fmt.Errorf("provide between 1 and %d files", MaxFiles)
	}
	seen, total, entry := map[string]bool{}, 0, false
	for _, f := range files {
		if !safeName.MatchString(f.Name) || path.Clean(f.Name) != f.Name {
			return fmt.Errorf("invalid file name %q", f.Name)
		}
		if path.Ext(f.Name) != info.Extension {
			return fmt.Errorf("%q must end in %s", f.Name, info.Extension)
		}
		if seen[f.Name] {
			return fmt.Errorf("duplicate file %q", f.Name)
		}
		seen[f.Name] = true
		total += len(f.Content)
		entry = entry || f.Name == info.EntryFile
	}
	if !entry {
		return errors.New("a file named " + info.EntryFile + " is required")
	}
	if total > MaxBytes {
		return errors.New("source is larger than 64 KB")
	}
	return nil
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func clip(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 2000 {
		return s[:2000]
	}
	return s
}

var explanations = map[string]string{
	"syntax":  "The code breaks the grammar of the language. Check brackets, quotes and punctuation on and just above the reported line.",
	"compile": "The compiler rejected the program. Read the message, then check names, imports and types near the reported line.",
	"type":    "A value is used as the wrong type. Compare the declared type with what you pass or assign.",
	"runtime": "The program started but crashed while running. Follow the stack trace to the first line in your own file, and check indexes, nil/None values and input parsing.",
}

func diag(cat, file string, line, col int, message string) Diagnostic {
	return Diagnostic{Category: cat, Severity: "error", File: file, Line: line, Column: col, Message: clip(message), Explanation: explanations[cat]}
}
