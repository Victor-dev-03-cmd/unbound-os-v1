package main

import (
 "errors"
 "html/template"
 "net/http"
 "os/exec"
 "path/filepath"
 "strings"
)

type languageAdapter struct {
 ID, Name, Output string
 Extensions, Tools []string
}

// Built-in metadata only. No command execution or project-supplied plugins.
var languageAdapters = []languageAdapter{
 {"html", "HTML", "Restricted static preview", []string{".html", ".htm"}, nil},
 {"css", "CSS", "Browser styling", []string{".css"}, nil},
 {"javascript", "JavaScript", "Browser / terminal", []string{".js", ".mjs", ".cjs"}, []string{"node"}},
 {"typescript", "TypeScript", "Browser / terminal", []string{".ts", ".tsx"}, []string{"tsc", "node"}},
 {"python", "Python", "Terminal", []string{".py"}, []string{"python3"}},
 {"c", "C", "Terminal / native artifact", []string{".c", ".h"}, []string{"gcc"}},
 {"cpp", "C++", "Terminal / native artifact", []string{".cpp", ".cc", ".cxx", ".hpp"}, []string{"g++"}},
 {"rust", "Rust", "Terminal / native artifact", []string{".rs"}, []string{"rustc", "cargo"}},
 {"go", "Go", "Terminal / native artifact", []string{".go"}, []string{"go"}},
 {"java", "Java", "Terminal / JVM", []string{".java"}, []string{"javac", "java"}},
 {"php", "PHP", "Terminal / web", []string{".php"}, []string{"php"}},
 {"sql", "SQL", "Query results", []string{".sql"}, []string{"sqlite3"}},
}

func validateAdapters(entries []languageAdapter) error {
 ids, extensions := map[string]bool{}, map[string]bool{}
 for _, a := range entries {
  if a.ID=="" || a.Name=="" || a.Output=="" || ids[a.ID] || len(a.Extensions)==0 {return errors.New("invalid adapter metadata")}
  ids[a.ID]=true
  for _,ext:=range a.Extensions {
   if len(ext)<2 || ext[0]!='.' || ext!=strings.ToLower(ext) || !validFilename("x"+ext) || extensions[ext] {return errors.New("invalid or ambiguous extension")}
   extensions[ext]=true
  }
  for _,tool:=range a.Tools {if !validFilename(tool) && tool!="g++" {return errors.New("invalid tool name")}}
 }
 return nil
}
func detectLanguage(file string) string {
 ext:=strings.ToLower(filepath.Ext(file))
 for _,a:=range languageAdapters {for _,v:=range a.Extensions {if v==ext{return a.Name}}}
 return "Plain text / unregistered language"
}

type toolStatus struct {Name string; Found bool}
type adapterStatus struct {Adapter languageAdapter; Tools []toolStatus}
func discoverAdapters(lookup func(string)(string,error)) []adapterStatus {
 result:=make([]adapterStatus,0,len(languageAdapters))
 for _,a:=range languageAdapters {
  row:=adapterStatus{Adapter:a}
  for _,name:=range a.Tools {path,err:=lookup(name);row.Tools=append(row.Tools,toolStatus{name,err==nil&&filepath.IsAbs(path)})}
  result=append(result,row)
 }
 return result
}
var languagePage=template.Must(template.New("languages").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>UNBOUND Languages</title><style>body{background:#111820;color:#f0f4f8;font:16px system-ui;margin:2rem auto;max-width:65rem;padding:1rem}a{color:#9de2cc}td,th{padding:.5rem;border-bottom:1px solid #506171;text-align:left}</style><main><a href="/projects">Project Manager</a><h1>Language adapters</h1><p><a href="/kits">Language Kits</a></p><p>Built-in metadata and PATH discovery only. Found means a candidate executable was located, not verified or run. No automatic installation or execution. Only restricted HTML preview is implemented.</p><table><thead><tr><th>Language</th><th>Extensions</th><th>Planned output</th><th>Tool candidates</th></tr></thead><tbody>{{range .}}<tr><td>{{.Adapter.Name}}</td><td>{{range .Adapter.Extensions}}{{.}} {{end}}</td><td>{{.Adapter.Output}}</td><td>{{range .Tools}}{{.Name}}: {{if .Found}}Found{{else}}Not found{{end}}<br>{{else}}No separate CLI probe{{end}}</td></tr>{{end}}</tbody></table></main></html>`))
func (p *projects) languages(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
 if r.Host!=p.host{http.Error(w,"invalid host",403);return};if r.Method!="GET"{w.Header().Set("Allow","GET");http.Error(w,"method not allowed",405);return}
 if err:=validateAdapters(languageAdapters);err!=nil{http.Error(w,"adapter registry invalid",503);return}
 w.Header().Set("Content-Type","text/html; charset=utf-8");_ = languagePage.Execute(w,discoverAdapters(exec.LookPath))
}
