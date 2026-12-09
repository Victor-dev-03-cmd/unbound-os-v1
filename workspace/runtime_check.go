package main

import (
 "bytes"
 "context"
 "crypto/subtle"
 "encoding/json"
 "errors"
 "html/template"
 "mime"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
)

const diagnosticOutputLimit = 256 * 1024

type runtimeCheckResult struct {
 Status string
 Detail string
 Stdout string
 Stderr string
 ServiceInactive bool
}

type diagnosticBuffer struct { buf bytes.Buffer; overflow bool }
func (b *diagnosticBuffer) Write(p []byte) (int,error) {
 if len(p)>diagnosticOutputLimit-b.buf.Len(){b.overflow=true;return 0,errors.New("diagnostic output limit exceeded")}
 return b.buf.Write(p)
}

// The operator explicitly selects a trusted local runner at startup. Never
// accept an executable or arbitrary command arguments from the HTTP request.
func runtimeCheckBinary(path string) (string,error) {
 if !filepath.IsAbs(path){return "",errors.New("absolute runtime runner path required")}
 resolved,err:=filepath.EvalSymlinks(path);if err!=nil{return "",errors.New("runtime runner unavailable")}
 info,err:=os.Stat(resolved)
 if err!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0111==0||info.Mode().Perm()&0022!=0{return "",errors.New("runtime runner must be a regular executable not writable by group or others")}
 return resolved,nil
}

func runRuntimeCheck(bin,id string) runtimeCheckResult {
 sample,ok:=findRuntimeSample(id);if !ok{return runtimeCheckResult{Status:"CHECK",Detail:"Unknown fixed fixture."}}
 r:=runRuntimeSource(bin,sample.ID,sample.Source)
 if r.Status=="PASS"&&r.Stdout=="55\n"&&r.Stderr==""{r.Detail="Fixed "+sample.Name+" fixture completed.";return r}
 if r.Status!="BLOCKED"{r.Status="CHECK";r.Detail="Fixed fixture did not pass; inspect its CLI state before retrying."};return r
}

func runRuntimeSource(bin,id,source string) runtimeCheckResult {
 if _,ok:=findRuntimeSample(id);!ok&&id!="python-project"&&id!="c-project"&&id!="cpp-project"{return runtimeCheckResult{Status:"CHECK",Detail:"Unknown adapter."}}
 // Do not cancel on browser disconnect: let the runner finish cleanup.
 ctx,cancel:=context.WithTimeout(context.Background(),75*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,bin,"--trusted",id)
 cmd.Dir="/tmp";cmd.Stdin=strings.NewReader(source);cmd.WaitDelay=time.Second
 var out,stderr diagnosticBuffer;cmd.Stdout=&out;cmd.Stderr=&stderr
 err:=cmd.Run()
 if ctx.Err()!=nil||out.overflow||stderr.overflow{return runtimeCheckResult{Status:"CHECK",Detail:"Runner interrupted or output exceeded limit; inspect pending jobs before retrying."}}
 var r struct {Status,Stdout,Stderr,Detail string; ServiceInactive *bool `json:"service_inactive"`}
 if json.Unmarshal(out.buf.Bytes(),&r)!=nil||r.ServiceInactive==nil||len(r.Stdout)>16384||len(r.Stderr)>16384{return runtimeCheckResult{Status:"CHECK",Detail:"Invalid runner response; inspect pending jobs before retrying."}}
 if err==nil&&r.Status=="PASS"&&*r.ServiceInactive{return runtimeCheckResult{Status:"PASS",Detail:"Trusted source completed.",Stdout:r.Stdout,Stderr:r.Stderr,ServiceInactive:true}}
 status:="CHECK"
 if ee,ok:=err.(*exec.ExitError);ok&&ee.ExitCode()==1{if r.Status=="BLOCKED"{status="BLOCKED"}else if r.Status=="ERROR"&&*r.ServiceInactive{status="ERROR"}}
 return runtimeCheckResult{Status:status,Detail:"Runner did not pass; inspect its CLI state before retrying. "+r.Detail,Stdout:r.Stdout,Stderr:r.Stderr,ServiceInactive:*r.ServiceInactive}
}

type runtimeDiagnostic struct {host,csrf string; slot chan struct{}; run func(string)runtimeCheckResult}
func newRuntimeDiagnostic(host,csrf,bin string)*runtimeDiagnostic{return &runtimeDiagnostic{host:host,csrf:csrf,slot:make(chan struct{},1),run:func(id string)runtimeCheckResult{return runRuntimeCheck(bin,id)}}}

var runtimeCheckPage=template.Must(template.New("runtime-check").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>UNBOUND Runtime Diagnostic</title><style>body{background:#111820;color:#f0f4f8;font:16px system-ui;margin:2rem auto;max-width:55rem;padding:1rem}a{color:#9de2cc}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#1c2732;padding:1rem}button{font:inherit;padding:.6rem}</style><main><a href="/projects">Project Manager</a><h1>Studio runtime diagnostic</h1><p>Runs only built-in trusted fixtures. No project source is executed. Select one language; expected output is 55.</p><form method="post" action="/runtime-check"><input type="hidden" name="csrf" value="{{.CSRF}}"><label for="language">Language</label> <select id="language" name="language">{{range .Samples}}<option value="{{.ID}}"{{if eq .ID $.Selected.ID}} selected{{end}}>{{.Name}}</option>{{end}}</select> <button type="submit">Run fixed diagnostic</button></form>{{if .Result}}<h2>{{.Selected.Name}} fixture</h2><pre>{{.Selected.Source}}</pre><h2>{{.Result.Status}}</h2><p>{{.Result.Detail}}</p><h3>Standard output</h3><pre>{{.Result.Stdout}}</pre><h3>Standard error</h3><pre>{{.Result.Stderr}}</pre><p>Service inactive verified: {{.Result.ServiceInactive}}</p>{{end}}</main></html>`))

func (d *runtimeDiagnostic) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","same-origin");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
 if r.Host!=d.host{http.Error(w,"invalid host",403);return}
 if r.URL.RawQuery!=""{http.Error(w,"unexpected query",400);return}
 if r.Method!="GET"&&r.Method!="POST"{w.Header().Set("Allow","GET, POST");http.Error(w,"method not allowed",405);return}
 var result *runtimeCheckResult
 selected:=runtimeSamples[0]
 if r.Method=="POST"{
  if r.Header.Get("Origin")!="http://"+d.host{http.Error(w,"invalid origin",403);return}
  kind,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil||kind!="application/x-www-form-urlencoded"{http.Error(w,"invalid form",415);return}
  r.Body=http.MaxBytesReader(w,r.Body,1024)
  if r.ParseForm()!=nil||len(r.PostForm)!=2||len(r.PostForm["csrf"])!=1||len(r.PostForm["language"])!=1{http.Error(w,"invalid form",400);return}
  if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")),[]byte(d.csrf))!=1{http.Error(w,"invalid form token",403);return}
  sample,ok:=findRuntimeSample(r.PostForm.Get("language"));if !ok{http.Error(w,"unknown fixed fixture",400);return};selected=sample
  select{case d.slot<-struct{}{}:defer func(){<-d.slot}();default:http.Error(w,"runtime diagnostic busy",503);return}
  v:=d.run(selected.ID);result=&v
 }
 w.Header().Set("Content-Type","text/html; charset=utf-8")
 _=runtimeCheckPage.Execute(w,struct{CSRF string;Result *runtimeCheckResult;Samples []runtimeSample;Selected runtimeSample}{d.csrf,result,runtimeSamples,selected})
}
