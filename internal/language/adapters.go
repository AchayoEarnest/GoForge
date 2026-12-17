package language

import (
	"regexp"
	"strings"
)

type goLang struct{}

func (goLang) Info() Info {
	return Info{ID: "go", Name: "Go", Version: "1.24", Extension: ".go", EntryFile: "main.go", CanFormat: true, Image: "goforge-runtime-go", MemoryMB: 512,
		Starter: "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, GoForge!\")\n}\n"}
}
func (goLang) Prepare(f []File) []File {
	return append(f[:len(f):len(f)], File{"go.mod", "module app\n\ngo 1.24\n"})
}
func (goLang) Compile([]File) [][]string {
	// The image's prewarmed cache is read-only, so link it into tmpfs first.
	return [][]string{{"cp", "-rs", "/gocache", "/tmp/gocache"},
		// Go rewrites trim.txt when it is a day old, which fails on the read-only original.
		{"rm", "-f", "/tmp/gocache/trim.txt"}, {"go", "build", "-o", "/work/app.bin", "."}}
}
func (goLang) Run() []string    { return []string{"/work/app.bin"} }
func (goLang) Format() []string { return []string{"gofmt"} }

var goErr = regexp.MustCompile(`(?m)^(?:\./)?([\w/-]+\.go):(\d+):(\d+): (.+)$`)
var goPanic = regexp.MustCompile(`(?m)^\s+/work/([\w/-]+\.go):(\d+)`)

func (goLang) Diagnose(out string, compiling bool) []Diagnostic {
	if !compiling {
		d := diag("runtime", "", 0, 0, out)
		if m := goPanic.FindStringSubmatch(out); m != nil {
			d.File, d.Line = m[1], atoi(m[2])
		}
		return []Diagnostic{d}
	}
	var ds []Diagnostic
	for _, m := range goErr.FindAllStringSubmatch(out, 20) {
		cat := "compile"
		if strings.HasPrefix(m[4], "syntax error") {
			cat = "syntax"
		} else if strings.Contains(m[4], "cannot use") || strings.Contains(m[4], "mismatched types") {
			cat = "type"
		}
		ds = append(ds, diag(cat, m[1], atoi(m[2]), atoi(m[3]), m[4]))
	}
	if ds == nil {
		ds = []Diagnostic{diag("compile", "", 0, 0, out)}
	}
	return ds
}

type python struct{}

func (python) Info() Info {
	return Info{ID: "python", Name: "Python", Version: "3", Extension: ".py", EntryFile: "main.py", Image: "goforge-runtime-python", MemoryMB: 256,
		Starter: "print(\"Hello, GoForge!\")\n"}
}
func (python) Prepare(f []File) []File { return f }
func (python) Compile(files []File) [][]string {
	cmd := []string{"python3", "-B", "-I", "-c", "import sys\nfor p in sys.argv[1:]:\n    compile(open(p,encoding='utf-8').read(), p, 'exec')"}
	for _, f := range files {
		cmd = append(cmd, f.Name)
	}
	return [][]string{cmd}
}
func (python) Run() []string    { return []string{"python3", "-B", "main.py"} }
func (python) Format() []string { return nil }

var pyFrame = regexp.MustCompile(`File "(?:/work/)?([\w/-]+\.py)", line (\d+)`)

func (python) Diagnose(out string, compiling bool) []Diagnostic {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	cat := "runtime"
	if compiling {
		cat = "syntax"
	}
	d := diag(cat, "", 0, 0, lines[len(lines)-1])
	if all := pyFrame.FindAllStringSubmatch(out, -1); all != nil {
		last := all[len(all)-1]
		d.File, d.Line = last[1], atoi(last[2])
	}
	return []Diagnostic{d}
}

type javascript struct{}

func (javascript) Info() Info {
	return Info{ID: "javascript", Name: "JavaScript", Version: "Node.js 22", Extension: ".js", EntryFile: "main.js", Image: "goforge-runtime-javascript", MemoryMB: 256,
		Starter: "console.log(\"Hello, GoForge!\");\n"}
}
func (javascript) Prepare(f []File) []File { return f }
func (javascript) Compile(files []File) [][]string {
	var cmds [][]string
	for _, f := range files {
		cmds = append(cmds, []string{"node", "--check", f.Name})
	}
	return cmds
}
func (javascript) Run() []string    { return []string{"node", "main.js"} }
func (javascript) Format() []string { return nil }

var jsFrame = regexp.MustCompile(`/work/(?:out/)?([\w/-]+\.[jt]s):(\d+)(?::(\d+))?`)
var jsError = regexp.MustCompile(`(?m)^\w*Error\b.*$`)

func (javascript) Diagnose(out string, compiling bool) []Diagnostic {
	cat := "runtime"
	if compiling {
		cat = "syntax"
	}
	message := out
	if m := jsError.FindString(out); m != "" {
		message = m
	}
	d := diag(cat, "", 0, 0, message)
	if m := jsFrame.FindStringSubmatch(out); m != nil {
		d.File, d.Line, d.Column = m[1], atoi(m[2]), atoi(m[3])
	}
	return []Diagnostic{d}
}

type typescript struct{}

func (typescript) Info() Info {
	return Info{ID: "typescript", Name: "TypeScript", Version: "5", Extension: ".ts", EntryFile: "main.ts", Image: "goforge-runtime-typescript", MemoryMB: 512,
		Starter: "const name: string = \"GoForge\";\nconsole.log(`Hello, ${name}!`);\n"}
}
func (typescript) Prepare(f []File) []File { return f }
func (typescript) Compile(files []File) [][]string {
	// --lib omits the DOM: code runs on Node, and DOM globals such as `name` would
	// clash with ordinary variable names.
	cmd := []string{"tsc", "--strict", "--lib", "es2022", "--target", "es2022", "--module", "commonjs", "--rootDir", ".", "--outDir", "out",
		"--typeRoots", "/opt/types/node_modules/@types", "--types", "node", "--skipLibCheck", "--pretty", "false"}
	for _, f := range files {
		cmd = append(cmd, f.Name)
	}
	return [][]string{cmd}
}
func (typescript) Run() []string    { return []string{"node", "out/main.js"} }
func (typescript) Format() []string { return nil }

var tsErr = regexp.MustCompile(`(?m)^([\w/-]+\.ts)\((\d+),(\d+)\): error (TS(\d+): .+)$`)

func (typescript) Diagnose(out string, compiling bool) []Diagnostic {
	if !compiling {
		// Line numbers refer to the emitted JavaScript, so do not report them.
		d := javascript{}.Diagnose(out, false)
		d[0].File, d[0].Line, d[0].Column = "", 0, 0
		return d
	}
	var ds []Diagnostic
	for _, m := range tsErr.FindAllStringSubmatch(out, 20) {
		cat := "type"
		if strings.HasPrefix(m[5], "1") && len(m[5]) == 4 {
			cat = "syntax"
		}
		ds = append(ds, diag(cat, m[1], atoi(m[2]), atoi(m[3]), m[4]))
	}
	if ds == nil {
		ds = []Diagnostic{diag("compile", "", 0, 0, out)}
	}
	return ds
}
