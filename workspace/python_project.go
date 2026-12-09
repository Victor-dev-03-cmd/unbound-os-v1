package main

import (
 "crypto/subtle"
 "html/template"
 "mime"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
 "unbound.local/runtime/projectbundle"
)

type pythonProjectRunner struct {
 host,csrf string
 slot chan struct{}
 confirmation runConfirmation
 load func(int64,string)(string,projectbundle.Bundle,int)
 run func(projectbundle.Bundle)runtimeCheckResult
}

var pythonProjectPage=template.Must(template.New("python-project").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>UNBOUND Project Run</title><style>body{background:#111820;color:#f0f4f8;font:16px system-ui;margin:2rem auto;max-width:65rem;padding:1rem}a{color:#9de2cc}pre,textarea{white-space:pre-wrap;overflow-wrap:anywhere;background:#1c2732;color:#f0f4f8;padding:1rem}textarea{box-sizing:border-box;width:100%;min-height:6rem}button{font:inherit;padding:.6rem}</style><main><a href="/files?id={{.ID}}&amp;file={{.Bundle.Entry}}">Back to source editor</a><h1>Trusted {{.Language}} project: {{.Name}}</h1><p>{{if .Compiled}}<strong>Selected source: {{.Bundle.Entry}}</strong>. All included translation units compile and link together; exactly one main() is required. The selected source chooses the compiler, not a separate entry point.{{else}}<strong>Entry point: {{.Bundle.Entry}}</strong>. Only this file starts execution; imported modules run when referenced. All saved flat .py files are included.{{end}} Review every file. Trusted local operator only; not for untrusted students or shared/public systems.</p>{{range .Bundle.Files}}<h3>{{.Name}} {{if $.Compiled}}{{if eq .Name $.Bundle.Entry}}(selected source){{end}}{{else}}{{if eq .Name $.Bundle.Entry}}(entry point){{else}}<a href="/trusted-project?id={{$.ID}}&amp;file={{.Name}}">Use as entry point</a>{{end}}{{end}}</h3><pre>{{.Source}}</pre>{{end}}<p>Project revision: {{.Revision}}</p>{{if .Token}}<form method="post" action="/trusted-project?id={{.ID}}&amp;file={{.Bundle.Entry}}"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="revision" value="{{.Revision}}"><input type="hidden" name="run_token" value="{{.Token}}"><label for="input">Program input (optional, 8 KiB maximum, supplied before execution; not an interactive terminal)</label><p>{{if .Compiled}}Supply stdin values here before execution. Blank input reaches EOF.{{else}}For input(), type values in the box below, one per line. For example, enter 7 here, not inside input(7). Blank input reaches EOF.{{end}}</p><textarea id="input" name="input" placeholder="7"></textarea><label><input type="checkbox" name="confirm" value="trusted" required> I reviewed all included files and trust this code.</label> <button type="submit">Run trusted {{.Language}} project</button></form>{{else}}<p><a href="/trusted-project?id={{.ID}}&amp;file={{.Bundle.Entry}}">Review again to run another time</a></p>{{end}}{{if .Result}}<h2>{{.Result.Status}}</h2><p>{{.Result.Detail}}</p><h3>Standard output</h3><pre>{{.Result.Stdout}}</pre><h3>Standard error</h3><pre>{{.Result.Stderr}}</pre><p>Service inactive verified: {{.Result.ServiceInactive}}</p>{{end}}</main></html>`))

func (d *pythonProjectRunner) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","same-origin");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
 if r.Host!=d.host{http.Error(w,"invalid host",403);return}
 if r.Method!="GET"&&r.Method!="POST"{w.Header().Set("Allow","GET, POST");http.Error(w,"method not allowed",405);return}
 q,e:=url.ParseQuery(r.URL.RawQuery);id,err:=strconv.ParseInt(q.Get("id"),10,64);file:=q.Get("file")
 if e!=nil||err!=nil||id<=0||strconv.FormatInt(id,10)!=q.Get("id")||len(q)!=2||len(q["id"])!=1||len(q["file"])!=1||projectbundle.Adapter(file)==""{http.Error(w,"invalid project or selected source",400);return}
 if r.Method=="POST"{
  if r.Header.Get("Origin")!="http://"+d.host{http.Error(w,"invalid origin",403);return}
  kind,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil||kind!="application/x-www-form-urlencoded"{http.Error(w,"invalid form",415);return}
  r.Body=http.MaxBytesReader(w,r.Body,3*projectbundle.MaxInput+2048)
  if r.ParseForm()!=nil||len(r.PostForm)!=5||len(r.PostForm["csrf"])!=1||len(r.PostForm["revision"])!=1||len(r.PostForm["run_token"])!=1||len(r.PostForm["confirm"])!=1||len(r.PostForm["input"])!=1||r.PostForm.Get("confirm")!="trusted"{http.Error(w,"explicit confirmation required",400);return}
  if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")),[]byte(d.csrf))!=1{http.Error(w,"invalid form token",403);return}
  select{case d.slot<-struct{}{}:defer func(){<-d.slot}();default:http.Error(w,"runtime busy",503);return}
 }
 name,b,status:=d.load(id,file);if status!=200{http.Error(w,"Project unavailable or invalid; use up to 16 flat identifier-named source/header files, 256 KiB total",status);return}
 revision,err:=projectbundle.Revision(b);if err!=nil||b.Entry!=file{http.Error(w,"invalid project snapshot",409);return}
 token:="";var result *runtimeCheckResult
 if r.Method=="POST"{
  if revision!=r.PostForm.Get("revision"){http.Error(w,"project changed; review all files again",409);return}
  b.Input=strings.ReplaceAll(r.PostForm.Get("input"),"\r\n","\n")
  if projectbundle.Validate(b)!=nil{http.Error(w,"invalid program input",400);return}
  if !d.confirmation.consume(r.PostForm.Get("run_token"),id,file,revision,time.Now()){http.Error(w,"review expired or already used; reopen project review",409);return}
  v:=d.run(b);result=&v
 }else{token,err=d.confirmation.issue(id,file,revision,time.Now());if err!=nil{http.Error(w,"cannot create review confirmation",503);return}}
 w.Header().Set("Content-Type","text/html; charset=utf-8")
 language:=map[string]string{"python-project":"Python","c-project":"C","cpp-project":"C++"}[projectbundle.Adapter(file)]
 _=pythonProjectPage.Execute(w,struct{ID int64;Name,Revision,Token,CSRF,Language string;Compiled bool;Bundle projectbundle.Bundle;Result *runtimeCheckResult}{id,name,revision,token,d.csrf,language,language!="Python",b,result})
}
