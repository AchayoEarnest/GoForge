"use client";
import Editor, { loader, type Monaco, type OnMount } from "@monaco-editor/react";
import { useCallback, useEffect, useRef, useState } from "react";
import { api, type Diagnostic, type Execution, type Language, type Outcome, type SourceFile } from "@/lib/api";
import { useApi } from "@/lib/use-api";
import { Status, verdictText } from "./ui";

// Monaco's background workers need an absolute URL.
if (typeof window !== "undefined") loader.config({ paths: { vs: `${window.location.origin}/vs` } });

// The editor checks syntax only. It does not know the Node environment, so its
// type errors would be misleading; real ones come from the compiler on Run.
function configureEditor(m: Monaco) {
  for (const d of [m.languages.typescript.typescriptDefaults, m.languages.typescript.javascriptDefaults]) {
    d.setDiagnosticsOptions({ noSemanticValidation: true, noSuggestionDiagnostics: true });
  }
}

function load(key: string): SourceFile[] | null {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(key) ?? "null");
    return Array.isArray(v) && v.length ? (v as SourceFile[]) : null;
  } catch { return null; }
}

interface Props { storageKey: string; challenge?: string; starters?: Record<string, string>; only?: string;
  /** Server-saved files. When given, nothing is kept in browser storage. */
  saved?: { files: SourceFile[]; onChange: (files: SourceFile[]) => void } }

export function Workspace({ storageKey, challenge, starters, only, saved }: Props) {
  const { data: all, error } = useApi<Language[]>("/languages");
  const languages = only ? all?.filter((l) => l.id === only) : all;
  const [langId, setLangId] = useState("go");
  const lang = languages?.find((l) => l.id === langId) ?? languages?.[0];
  if (languages && !lang) return <p className="card">This language is currently disabled.</p>;
  if (!lang || !languages) return <Status error={error} />;
  return <Session key={lang.id} {...{ storageKey, challenge, starters, saved, lang, languages, setLangId }} />;
}

function Session({ storageKey, challenge, starters, saved, lang, languages, setLangId }: Props & { lang: Language; languages: Language[]; setLangId: (id: string) => void }) {
  const key = `gf:${storageKey}:${lang.id}`;
  const starter: SourceFile[] = [{ name: lang.entryFile, content: starters?.[lang.id] ?? lang.starter }];
  // Drafts are a per-browser convenience; this component only renders on the client.
  const [files, setFiles] = useState<SourceFile[]>(() => saved?.files ?? load(key) ?? starter);
  const [active, setActive] = useState(0);
  const [stdin, setStdin] = useState("");
  const [busy, setBusy] = useState("");
  const [jobId, setJobId] = useState<number>();
  const [outcome, setOutcome] = useState<Outcome>();
  const [message, setMessage] = useState("");
  const [theme, setTheme] = useState("vs-dark");
  const [fontSize, setFontSize] = useState(14);
  const editor = useRef<Parameters<OnMount>[0]>(null);
  const monaco = useRef<Monaco>(null);
  const alive = useRef(true);

  useEffect(() => {
    alive.current = true;
    const sync = () => setTheme(document.documentElement.dataset.theme === "light" ? "light" : "vs-dark");
    sync();
    window.addEventListener("themechange", sync);
    return () => { alive.current = false; window.removeEventListener("themechange", sync); };
  }, []);
  const onChange = saved?.onChange;
  useEffect(() => {
    if (onChange) onChange(files);
    else try { localStorage.setItem(key, JSON.stringify(files)); } catch { /* drafts are optional */ }
  }, [key, files, onChange]);

  const file = files[active] ?? files[0];
  const edit = (content: string) => setFiles((fs) => fs.map((f) => (f.name === file.name ? { ...f, content } : f)));

  const mark = useCallback((diagnostics: Diagnostic[]) => {
    const m = monaco.current, model = editor.current?.getModel();
    if (!m || !model) return;
    m.editor.setModelMarkers(model, "judge", diagnostics.filter((d) => d.line && d.file === file.name).map((d) => ({
      startLineNumber: d.line!, startColumn: d.column || 1, endLineNumber: d.line!, endColumn: model.getLineMaxColumn(Math.min(d.line!, model.getLineCount())),
      message: d.message, severity: m.MarkerSeverity.Error,
    })));
  }, [file.name]);
  useEffect(() => mark(outcome?.diagnostics ?? []), [outcome, mark]);

  async function execute(kind: "run" | "submit" | "format") {
    setBusy(kind); setMessage(""); setOutcome(undefined);
    try {
      const body = { language: lang.id, files: kind === "format" ? [file] : files, stdin: kind === "run" ? stdin : "", idempotencyKey: crypto.randomUUID() };
      const path = kind === "submit" ? `/challenges/${challenge}/submit` : `/code/${kind}`;
      const { jobId } = await api<{ jobId: number }>(path, body);
      setJobId(jobId);
      for (let i = 0; alive.current && i < 400; i++) {
        const e = await api<Execution>(`/executions/${jobId}`);
        if (e.status === "queued" || e.status === "running") {
          if (i === 40 && e.status === "queued") setMessage("Still queued. The execution worker may be busy or offline.");
          await new Promise((r) => setTimeout(r, 400));
          continue;
        }
        if (e.status === "cancelled") setMessage("Cancelled.");
        else if (kind === "format" && e.result?.formatted) edit(e.result.formatted);
        else {
          setMessage("");
          setOutcome(e.result ?? undefined);
        }
        return;
      }
      setMessage("No result yet. Try again shortly.");
    } catch (e) {
      setMessage((e as Error).message);
    } finally {
      setBusy(""); setJobId(undefined);
    }
  }

  // Monaco keeps the first command registered, so call through a ref.
  const runRef = useRef(execute);
  useEffect(() => { runRef.current = execute; });
  const onMount: OnMount = (ed, m) => {
    editor.current = ed; monaco.current = m;
    ed.addCommand(m.KeyMod.CtrlCmd | m.KeyCode.Enter, () => void runRef.current("run"));
  };

  function addFile() {
    const name = window.prompt(`New file name (ending in ${lang.extension})`, `helper${lang.extension}`)?.trim();
    if (!name) return;
    if (!name.endsWith(lang.extension) || name.includes("..") || files.some((f) => f.name === name)) { setMessage("Choose a new name with the correct extension."); return; }
    setFiles([...files, { name, content: lang.id === "go" ? "package main\n" : "" }]);
    setActive(files.length);
  }

  return (
    <div className="min-w-0 space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <label className="text-sm"><span className="sr-only">Language</span>
          <select className="field !w-auto" value={lang.id} disabled={!!busy} onChange={(e) => setLangId(e.target.value)}>
            {languages.map((l) => <option key={l.id} value={l.id}>{l.name} ({l.version})</option>)}
          </select>
        </label>
        <button className="btn" disabled={!!busy} onClick={() => execute("run")} title="Ctrl/Cmd + Enter">{busy === "run" ? "Running…" : "Run"}</button>
        {challenge && <button className="btn !bg-emerald-700" disabled={!!busy} onClick={() => execute("submit")}>{busy === "submit" ? "Judging…" : "Submit"}</button>}
        {lang.canFormat && <button className="btn-ghost" disabled={!!busy} onClick={() => execute("format")}>Format</button>}
        {jobId && <button className="btn-ghost" onClick={() => api(`/executions/${jobId}/cancel`, {}).catch(() => {})}>Cancel</button>}
        <button className="btn-ghost ml-auto" aria-label="Smaller text" onClick={() => setFontSize((s) => Math.max(11, s - 1))}>A−</button>
        <button className="btn-ghost" aria-label="Larger text" onClick={() => setFontSize((s) => Math.min(24, s + 1))}>A+</button>
        <button className="btn-ghost" disabled={!!busy} onClick={() => { if (window.confirm("Replace your code with the starter?")) { setFiles(starter); setActive(0); } }}>Reset</button>
      </div>
      <div className="overflow-hidden rounded-xl border border-line">
        <div className="flex flex-wrap gap-1 border-b border-line bg-surface p-1 font-mono text-sm">
          {files.map((f, i) => (
            <span key={f.name} className={`flex rounded ${f === file ? "bg-bg" : "text-muted"}`}>
              <button className="px-3 py-1" onClick={() => setActive(i)}>{f.name}</button>
              {f.name !== lang.entryFile && <button className="pr-2" aria-label={`Delete ${f.name}`}
                onClick={() => { if (window.confirm(`Delete ${f.name}?`)) { setFiles(files.filter((x) => x !== f)); setActive(0); } }}>×</button>}
            </span>
          ))}
          <button className="px-3 py-1 text-muted" onClick={addFile}>+ File</button>
        </div>
        <Editor height="max(420px, 62dvh)" theme={theme} path={`${key}/${file.name}`} language={lang.id} value={file.content}
          onChange={(v) => edit(v ?? "")} beforeMount={configureEditor} onMount={onMount} options={{ minimap: { enabled: false }, fontSize, automaticLayout: true, scrollBeyondLastLine: false }} />
      </div>
      <label className="block text-sm">Standard input (used by Run)
        <textarea className="field mt-1 font-mono" rows={3} value={stdin} onChange={(e) => setStdin(e.target.value)} />
      </label>
      <Console outcome={outcome} message={message} busy={!!busy} />
    </div>
  );
}

function Console({ outcome: o, message, busy }: { outcome?: Outcome; message: string; busy: boolean }) {
  const good = o && ["accepted", "completed"].includes(o.verdict);
  return (
    <section aria-live="polite" aria-label="Console" className="card space-y-3 text-sm">
      {!o && <p className="text-muted">{message || (busy ? "Working in the sandbox…" : "Output appears here.")}</p>}
      {o && <>
        <p><strong className={good ? "text-ok" : "text-bad"}>{verdictText(o.verdict)}</strong>
          {o.total > 0 && ` · ${o.passed}/${o.total} tests passed`}
          {o.tests ? "" : o.verdict !== "compile_error" && ` · exit ${o.exitCode} · ${o.timeMs} ms (wall clock)`}</p>
        {o.diagnostics.map((d, i) => <div key={i} className="rounded-lg border border-line p-3">
          <p className="font-semibold">{d.category} error{d.file && ` · ${d.file}:${d.line}${d.column ? `:${d.column}` : ""}`}</p>
          <pre className="mt-1 whitespace-pre-wrap text-bad">{d.message}</pre><p className="mt-1 text-muted">{d.explanation}</p></div>)}
        {o.stdout && <div><h3 className="text-muted">stdout</h3><pre className="max-h-64 overflow-auto whitespace-pre-wrap">{o.stdout}</pre></div>}
        {o.stderr && <details open={!o.diagnostics.length}><summary className="text-muted">stderr / compiler output</summary><pre className="max-h-64 overflow-auto whitespace-pre-wrap">{o.stderr}</pre></details>}
        {o.tests && <ul className="space-y-1">{o.tests.map((t) => <li key={t.index}>
          <details><summary><span className={t.verdict === "accepted" ? "text-ok" : "text-bad"}>{t.verdict === "accepted" ? "✓" : "✗"}</span> Test {t.index}{t.hidden && " (hidden)"} — {verdictText(t.verdict)}</summary>
            {t.hidden ? <p className="pl-4 text-muted">Input and output are not shown for hidden tests.</p>
              : <pre className="whitespace-pre-wrap pl-4">{`input:\n${t.input ?? ""}\nexpected:\n${t.expected ?? ""}\nyour output:\n${t.actual ?? ""}`}</pre>}
          </details></li>)}</ul>}
      </>}
    </section>
  );
}
