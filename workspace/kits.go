package main

import (
 "errors"
 "html/template"
 "net/http"
 "os/exec"
 "strings"
 kit "unbound.local/runtime"
)

// Candidate package names for Ubuntu 24.04 only, not a resolved dependency lock.
var kitPackages = map[string][]string{
 "html": {}, "css": {},
 "javascript": {"nodejs", "npm"}, "typescript": {"nodejs", "node-typescript"},
 "python": {"python3", "python3-venv"},
 "c": {"build-essential"}, "cpp": {"build-essential"},
 "rust": {"rustc", "cargo"}, "go": {"golang-go"},
 "java": {"default-jdk-headless"}, "php": {"php-cli"}, "sql": {"sqlite3"},
}

type kitPlan struct { Name, Status, Simulation string; Packages []string; Profile kit.Profile }

func plans(lookup func(string)(string,error)) ([]kitPlan,error) {
 if err:=validateAdapters(languageAdapters);err!=nil{return nil,err}
 if len(kitPackages)!=len(languageAdapters){return nil,errors.New("kit mapping incomplete")}
 result:=make([]kitPlan,0,len(languageAdapters))
 for _,row:=range discoverAdapters(lookup){
  packages,ok:=kitPackages[row.Adapter.ID];if !ok{return nil,errors.New("missing kit")}
  for _,p:=range packages{if len(p)==0||p[0]=='-'||strings.Trim(p,"abcdefghijklmnopqrstuvwxyz0123456789+-.")!=""{return nil,errors.New("invalid package name")}}
  plan:=kitPlan{Name:row.Adapter.Name,Packages:packages,Status:"Candidate tools found; compatibility unverified"}
  if len(row.Tools)==0{plan.Status="No separate CLI probe; web support restricted"}else{for _,tool:=range row.Tools{if !tool.Found{plan.Status="One or more candidate tools missing";break}}}
  profile,ok:=kit.Lookup(row.Adapter.ID);if !ok{return nil,errors.New("missing runtime profile")};plan.Profile=profile
  if len(packages)>0{plan.Simulation="apt-get -s install --no-install-recommends "+strings.Join(packages," ")}
  result=append(result,plan)
 }
 return result,nil
}

var kitsPage=template.Must(template.New("kits").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>UNBOUND Language Kits</title><style>body{background:#111820;color:#f0f4f8;font:16px system-ui;margin:2rem auto;max-width:65rem;padding:1rem}a{color:#9de2cc}section{border:1px solid #506171;padding:1rem;margin:1rem 0}code{overflow-wrap:anywhere}</style><main><a href="/languages">Language adapters</a><h1>Language Kits</h1><p>Lightweight candidates first. Ubuntu 24.04 compatibility package plans only. Not a package installer. Commands below simulate APT dependency resolution; run manually on that distribution only. Existing custom tools may differ from distribution versions. No download, installation or code execution here.</p>{{range .}}<section><h2>{{.Name}}</h2><p>Lightweight candidate: {{.Profile.Lightweight}}</p><p>Optional compatibility: {{.Profile.Compatibility}}</p>{{if .Profile.Probe}}<p>Manual trusted fixture probe: {{.Profile.Probe}}</p>{{end}}<p>Existing tool discovery: {{.Status}}</p>{{if .Packages}}<p>Compatibility candidate packages: {{range .Packages}}{{.}} {{end}}</p><p>Simulation: <code>{{.Simulation}}</code></p>{{else}}<p>No package plan yet.</p>{{end}}</section>{{end}}</main></html>`))
func (p *projects) kits(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
 if r.Host!=p.host{http.Error(w,"invalid host",403);return};if r.Method!="GET"{w.Header().Set("Allow","GET");http.Error(w,"method not allowed",405);return}
 rows,err:=plans(exec.LookPath);if err!=nil{http.Error(w,"kit catalog unavailable",503);return}
 w.Header().Set("Content-Type","text/html; charset=utf-8");_ = kitsPage.Execute(w,rows)
}
