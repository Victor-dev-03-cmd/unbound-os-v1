package main

import (
 "crypto/subtle"
 "errors"
 "html/template"
 "mime"
 "net/http"
 "net/url"
 "os"
 "strconv"
 "strings"
)

const fileLimit = 64
var errFileLimit = errors.New("file limit reached")

// Flat, portable ASCII names only. Contents may be UTF-8 in any language.
func validFilename(name string) bool {
 if len(name)<1 || len(name)>80 || name[0]=='.' || name[len(name)-1]=='.' || strings.Contains(name,"..") {return false}
 for _,c:=range name {if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='_'||c=='-'||c=='.'){return false}}
 return true
}
func listSources(root string,id int64)([]string,error){
 dir,err:=sourceDir(root,id,false);if os.IsNotExist(err){return []string{},nil};if err!=nil{return nil,err}
 entries,err:=os.ReadDir(dir);if err!=nil{return nil,err};if len(entries)>fileLimit{return nil,errFileLimit}
 names:=make([]string,0,len(entries));for _,entry:=range entries{if !validFilename(entry.Name())||!entry.Type().IsRegular(){return nil,errors.New("unexpected source entry")};names=append(names,entry.Name())};return names,nil
}
var filesPage=template.Must(template.New("files").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>UNBOUND Files</title><style>body{background:#111820;color:#f0f4f8;font:16px system-ui;margin:2rem auto;max-width:65rem;padding:1rem}a{color:#9de2cc}textarea{width:100%;min-height:22rem;box-sizing:border-box;background:#1c2732;color:#f0f4f8;font:15px monospace}input,button{font:inherit;padding:.5rem}li{margin:.4rem}</style><main><a href="/projects">Project Manager</a><h1>{{.Name}} — Source files</h1><p><a href="/languages">Language adapters</a></p><p>Flat UTF-8 files. 64 files per project, 64 KiB per file. Trusted local execution is optional.</p><ul>{{range .Files}}<li><a href="/files?id={{$.ID}}&amp;file={{.}}">{{.}}</a></li>{{else}}<li>No saved files yet.</li>{{end}}</ul><form method="get" action="/files"><input type="hidden" name="id" value="{{.ID}}"><label for="file">Open or create filename</label> <input id="file" name="file" maxlength="80" required placeholder="main.py"><button>Open</button></form>{{if .File}}<h2>{{.File}}</h2><p>Detected language: {{.Language}}</p><form method="post" action="/files?id={{.ID}}&amp;file={{.File}}"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="revision" value="{{.Revision}}"><label for="source">Source</label><textarea id="source" name="source" spellcheck="false">{{.Source}}</textarea><button>Save source</button></form><p>{{if eq .Revision "new"}}New file — not saved yet.{{else}}Saved on disk.{{end}}{{if .CanRun}} <a href="/trusted-run?id={{.ID}}&amp;file={{.File}}">Review and run trusted saved file</a>{{end}}{{if .CanProject}} · <a href="/trusted-project?id={{.ID}}&amp;file={{.File}}">Review and run multi-file project</a>{{end}}{{if eq .File "index.html"}} {{if ne .Revision "new"}}<a href="/preview?id={{.ID}}">Open saved preview</a>{{end}}{{end}}</p>{{end}}</main></html>`))
func (p *projects) files(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","same-origin");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
 if r.Host!=p.host{http.Error(w,"invalid host",403);return};if r.Method!="GET"&&r.Method!="POST"{w.Header().Set("Allow","GET, POST");http.Error(w,"method not allowed",405);return}
 q,e:=url.ParseQuery(r.URL.RawQuery);id,err:=strconv.ParseInt(q.Get("id"),10,64);file:=q.Get("file");if e!=nil||err!=nil||id<=0||len(q["id"])!=1||strconv.FormatInt(id,10)!=q.Get("id")||len(q)>2||(len(q)==2&&len(q["file"])!=1)||(q.Has("file")&&!validFilename(file)){http.Error(w,"invalid project or filename",400);return}
 if r.Method=="POST"{
  if file==""{http.Error(w,"filename required",400);return};if r.Header.Get("Origin")!="http://"+p.host{http.Error(w,"invalid origin",403);return};kind,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil||kind!="application/x-www-form-urlencoded"{http.Error(w,"invalid form",415);return};r.Body=http.MaxBytesReader(w,r.Body,3*sourceLimit+4096)
  if r.ParseForm()!=nil||len(r.PostForm)!=3||len(r.PostForm["csrf"])!=1||len(r.PostForm["revision"])!=1||len(r.PostForm["source"])!=1{http.Error(w,"invalid form",400);return};if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")),[]byte(p.csrf))!=1{http.Error(w,"invalid form token",403);return}
 }
 select{case p.slot<-struct{}{}:defer func(){<-p.slot}();default:http.Error(w,"project manager busy",503);return}
 rows,err:=p.store.list();if err!=nil{http.Error(w,"project list unavailable",503);return};name:="";for _,row:=range rows{if row.ID==id{name=row.Name;break}};if name==""{http.NotFound(w,r);return}
 if r.Method=="POST"{err=saveNamed(p.sourceRoot,id,file,r.PostForm.Get("revision"),r.PostForm.Get("source"));if errors.Is(err,errConflict)||errors.Is(err,errFileLimit){http.Error(w,err.Error(),409);return};if err!=nil{http.Error(w,"source could not be saved",400);return};http.Redirect(w,r,"/files?id="+strconv.FormatInt(id,10)+"&file="+url.QueryEscape(file),303);return}
 names,err:=listSources(p.sourceRoot,id);if err!=nil{http.Error(w,"file list unavailable",503);return};body,revision:="","";if file!=""{body,revision,err=readNamed(p.sourceRoot,id,file);if err!=nil{http.Error(w,"source unavailable",503);return}}
 w.Header().Set("Content-Type","text/html; charset=utf-8");_ = filesPage.Execute(w,struct{ID int64;Name,File,CSRF,Revision,Source,Language string;Files []string;CanRun,CanProject bool}{id,name,file,p.csrf,revision,body,detectLanguage(file),names,p.trustedRun!=nil&&revision!="new"&&trustedAdapter(file)!="",p.projectRun!=nil&&revision!="new"&&canPythonProject(file)})
}
