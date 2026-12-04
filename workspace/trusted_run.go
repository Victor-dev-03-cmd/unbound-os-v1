package main

import (
 "crypto/subtle"
 "html/template"
 "mime"
 "net/http"
 "net/url"
 "path/filepath"
 "strconv"
 "strings"
 "time"
 "unicode/utf8"
)

// Single-file, explicitly trusted local-owner pilot. Not a student sandbox.
func trustedAdapter(file string) string {
 if !validFilename(file){return ""}
 return map[string]string{".py":"python",".js":"quickjs",".c":"tcc",".cpp":"cpp",".ts":"typescript",".sql":"sql",".rs":"rust",".go":"go",".java":"java",".php":"php"}[strings.ToLower(filepath.Ext(file))]
}

type trustedSnapshot struct {Name,Source,Revision string}
type trustedProjectRunner struct {
 host,csrf string
 slot chan struct{}
 confirmation runConfirmation
 load func(int64,string)(trustedSnapshot,int)
 run func(string,string)runtimeCheckResult
}

var trustedRunPage=template.Must(template.New("trusted-run").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>UNBOUND Trusted Run</title><style>body{background:#111820;color:#f0f4f8;font:16px system-ui;margin:2rem auto;max-width:65rem;padding:1rem}a{color:#9de2cc}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#1c2732;padding:1rem}button{font:inherit;padding:.6rem}</style><main><a href="/files?id={{.ID}}&amp;file={{.File}}">Back to source editor</a><h1>Trusted local run: {{.File}}</h1><p>{{.Snapshot.Name}} · {{.Adapter}}</p><p>Owner-only pilot. Review the saved source. Run only code you trust. Not safe for untrusted student code. Only this file is sent; other project files are not mounted. No persistent build artifacts.</p><pre>{{.Snapshot.Source}}</pre><p>Revision: {{.Snapshot.Revision}}</p>{{if .Token}}<form method="post" action="/trusted-run?id={{.ID}}&amp;file={{.File}}"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="revision" value="{{.Snapshot.Revision}}"><input type="hidden" name="run_token" value="{{.Token}}"><label><input type="checkbox" name="confirm" value="trusted" required> I reviewed this saved revision and trust its code.</label> <button type="submit">Run trusted saved file</button></form>{{else}}<p><a href="/trusted-run?id={{.ID}}&amp;file={{.File}}">Review again to run another time</a></p>{{end}}{{if .Result}}<h2>{{.Result.Status}}</h2><p>{{.Result.Detail}}</p><h3>Standard output</h3><pre>{{.Result.Stdout}}</pre><h3>Standard error</h3><pre>{{.Result.Stderr}}</pre><p>Service inactive verified: {{.Result.ServiceInactive}}</p>{{end}}</main></html>`))

func (d *trustedProjectRunner) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","same-origin");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
 if r.Host!=d.host{http.Error(w,"invalid host",403);return}
 if r.Method!="GET"&&r.Method!="POST"{w.Header().Set("Allow","GET, POST");http.Error(w,"method not allowed",405);return}
 q,e:=url.ParseQuery(r.URL.RawQuery);id,err:=strconv.ParseInt(q.Get("id"),10,64);file:=q.Get("file")
 if e!=nil||err!=nil||id<=0||strconv.FormatInt(id,10)!=q.Get("id")||len(q)!=2||len(q["id"])!=1||len(q["file"])!=1||!validFilename(file){http.Error(w,"invalid project or file",400);return}
 adapter:=trustedAdapter(file);if adapter==""{http.Error(w,"unsupported single-file adapter",400);return}
 if r.Method=="POST"{
  if r.Header.Get("Origin")!="http://"+d.host{http.Error(w,"invalid origin",403);return}
  kind,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil||kind!="application/x-www-form-urlencoded"{http.Error(w,"invalid form",415);return}
  r.Body=http.MaxBytesReader(w,r.Body,1024)
  if r.ParseForm()!=nil||len(r.PostForm)!=4||len(r.PostForm["run_token"])!=1||len(r.PostForm["csrf"])!=1||len(r.PostForm["revision"])!=1||len(r.PostForm["confirm"])!=1||r.PostForm.Get("confirm")!="trusted"{http.Error(w,"explicit confirmation required",400);return}
  if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")),[]byte(d.csrf))!=1{http.Error(w,"invalid form token",403);return}
  select{case d.slot<-struct{}{}:defer func(){<-d.slot}();default:http.Error(w,"runtime busy",503);return}
 }
 snapshot,status:=d.load(id,file);if status!=200{http.Error(w,"saved source unavailable",status);return}
 if snapshot.Revision=="new"||snapshot.Source==""||len(snapshot.Source)>sourceLimit||!utf8.ValidString(snapshot.Source)||strings.ContainsRune(snapshot.Source,0){http.Error(w,"save valid nonempty source first",409);return}
 var result *runtimeCheckResult
 token:=""
 if r.Method=="POST"{
  if snapshot.Revision!=r.PostForm.Get("revision"){http.Error(w,"source changed; review saved revision again",409);return}
  if !d.confirmation.consume(r.PostForm.Get("run_token"),id,file,snapshot.Revision,time.Now()){http.Error(w,"review expired or already used; reopen saved file review",409);return}
  v:=d.run(adapter,snapshot.Source);result=&v
 }else{
  token,err=d.confirmation.issue(id,file,snapshot.Revision,time.Now());if err!=nil{http.Error(w,"cannot create review confirmation",503);return}
 }
 w.Header().Set("Content-Type","text/html; charset=utf-8")
 _=trustedRunPage.Execute(w,struct{ID int64;File,Adapter,CSRF,Token string;Snapshot trustedSnapshot;Result *runtimeCheckResult}{id,file,adapter,d.csrf,token,snapshot,result})
}
