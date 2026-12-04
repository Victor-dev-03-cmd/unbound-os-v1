package main

import (
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "errors"
 "html/template"
 "io"
 "mime"
 "net/http"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "syscall"
 "unicode/utf8"
)

const sourceLimit = 64*1024
const starter = "<!doctype html>\n<html lang=\"en\">\n<head><meta charset=\"utf-8\"><title>My project</title></head>\n<body><h1>Hello, UNBOUND!</h1></body>\n</html>\n"

// Paths are derived only from database IDs. This is a trusted single-user
// filesystem, not a sandbox against concurrent malicious same-UID processes.
func privateDir(path string, create bool) error {
 if create { if err:=os.Mkdir(path,0700); err!=nil && !os.IsExist(err) {return err} }
 info,err:=os.Lstat(path);if err!=nil{return err}
 st,ok:=info.Sys().(*syscall.Stat_t)
 if !info.IsDir() || info.Mode().Perm()!=0700 || !ok || st.Uid!=uint32(os.Geteuid()){return errors.New("unsafe source directory")};return nil
}
func sourceDir(root string,id int64,create bool)(string,error){
 if err:=privateDir(filepath.Dir(root),false);err!=nil{return "",err}
 if err:=privateDir(root,create);err!=nil{return "",err}
 dir:=filepath.Join(root,strconv.FormatInt(id,10));if err:=privateDir(dir,create);err!=nil{return "",err};return dir,nil
}
func readSource(root string,id int64)(string,string,error){return readNamed(root,id,"index.html")}
func readNamed(root string,id int64,file string)(string,string,error){
 if !validFilename(file){return "","",errors.New("invalid filename")}
 initial:="";if file=="index.html"{initial=starter}
 dir,err:=sourceDir(root,id,false);if os.IsNotExist(err){return initial,"new",nil};if err!=nil{return "","",err}
 f,err:=os.OpenFile(filepath.Join(dir,file),os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0)
 if os.IsNotExist(err){return initial,"new",nil};if err!=nil{return "","",err};defer f.Close()
 info,err:=f.Stat();if err!=nil{return "","",err};st,ok:=info.Sys().(*syscall.Stat_t)
 if !info.Mode().IsRegular() || info.Mode().Perm()!=0600 || !ok || st.Uid!=uint32(os.Geteuid()) || st.Nlink!=1{return "","",errors.New("unsafe source file")}
 b,err:=io.ReadAll(io.LimitReader(f,sourceLimit+1));if err!=nil||len(b)>sourceLimit||!utf8.Valid(b){return "","",errors.New("invalid source file")};sum:=sha256.Sum256(b);return string(b),hex.EncodeToString(sum[:]),nil
}
func saveSource(root string,id int64,revision,body string)error{return saveNamed(root,id,"index.html",revision,body)}
func saveNamed(root string,id int64,file,revision,body string)error{
 if len(body)>sourceLimit||!utf8.ValidString(body)||strings.ContainsRune(body,0){return errors.New("invalid source")}
 _,current,err:=readNamed(root,id,file);if err!=nil{return err};if current!=revision{return errConflict}
 if current=="new"{files,err:=listSources(root,id);if err!=nil{return err};if len(files)>=fileLimit{return errFileLimit}}
 dir,err:=sourceDir(root,id,true);if err!=nil{return err};f,err:=os.CreateTemp(dir,".source-*");if err!=nil{return err};defer os.Remove(f.Name());defer f.Close()
 if _,err=f.WriteString(body);err!=nil{return err};if err=f.Sync();err!=nil{return err};if err=f.Close();err!=nil{return err}
 return os.Rename(f.Name(),filepath.Join(dir,file))
}
var errConflict=errors.New("source changed; reload before saving")
var studioPage=template.Must(template.New("studio").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>UNBOUND Studio</title><style>body{font:16px system-ui,sans-serif;background:#111820;color:#f0f4f8;margin:0}main{max-width:65rem;margin:2rem auto;padding:1rem}a{color:#9de2cc}textarea{box-sizing:border-box;width:100%;min-height:24rem;background:#1c2732;color:#f0f4f8;font:15px monospace;padding:1rem;border:1px solid #506171}button{font:inherit;padding:.6rem;margin-top:1rem}</style><main><a href="/projects">Project Manager</a><h1>{{.Name}}</h1><p><a href="/files?id={{.ID}}">All source files</a>{{if .RuntimeCheck}} · <a href="/runtime-check">Runtime diagnostic (fixed fixture)</a>{{end}}</p><h2>index.html</h2><p>Source editor. Save before opening the static preview.</p><form method="post" action="/studio?id={{.ID}}"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="revision" value="{{.Revision}}"><label for="source">HTML source (64 KiB maximum)</label><textarea id="source" name="source" spellcheck="false">{{.Source}}</textarea><button type="submit">Save source</button></form><p>{{if eq .Revision "new"}}Starter template — not saved yet.{{else}}Saved on disk. <a href="/preview?id={{.ID}}">Open saved preview</a>{{end}}</p></main></html>`))
func (p *projects) studio(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'");w.Header().Set("Referrer-Policy","same-origin")
 if r.Host!=p.host{http.Error(w,"invalid host",403);return};if r.Method!="GET"&&r.Method!="POST"{w.Header().Set("Allow","GET, POST");http.Error(w,"method not allowed",405);return}
 q:=r.URL.Query();id,err:=strconv.ParseInt(q.Get("id"),10,64);if err!=nil||id<=0||len(q)!=1||len(q["id"])!=1||strconv.FormatInt(id,10)!=q.Get("id"){http.Error(w,"invalid project ID",400);return}
 if r.Method=="POST"{
  if r.Header.Get("Origin")!="http://"+p.host{http.Error(w,"invalid origin",403);return};kind,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil||kind!="application/x-www-form-urlencoded"{http.Error(w,"invalid form",415);return}
  r.Body=http.MaxBytesReader(w,r.Body,3*sourceLimit+4096);if r.ParseForm()!=nil||len(r.PostForm)!=3||len(r.PostForm["csrf"])!=1||len(r.PostForm["revision"])!=1||len(r.PostForm["source"])!=1{http.Error(w,"invalid form",400);return}
  if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")),[]byte(p.csrf))!=1{http.Error(w,"invalid form token",403);return}
  body:=r.PostForm.Get("source");if len(body)>sourceLimit||!utf8.ValidString(body)||strings.ContainsRune(body,0){http.Error(w,"invalid source",400);return}
 }
 select{case p.slot<-struct{}{}:defer func(){<-p.slot}();default:http.Error(w,"project manager busy",503);return}
 rows,err:=p.store.list();if err!=nil{http.Error(w,"project list unavailable",503);return};name:="";for _,row:=range rows{if row.ID==id{name=row.Name;break}};if name==""{http.NotFound(w,r);return}
 if r.Method=="POST"{err=saveSource(p.sourceRoot,id,r.PostForm.Get("revision"),r.PostForm.Get("source"));if errors.Is(err,errConflict){http.Error(w,"source changed; reload before saving",409);return};if err!=nil{http.Error(w,"source could not be saved",503);return};http.Redirect(w,r,"/studio?id="+strconv.FormatInt(id,10),303);return}
 body,revision,err:=readSource(p.sourceRoot,id);if err!=nil{http.Error(w,"source unavailable",503);return};w.Header().Set("Content-Type","text/html; charset=utf-8");_ = studioPage.Execute(w,struct{ID int64;Name,CSRF,Revision,Source string;RuntimeCheck bool}{id,name,p.csrf,revision,body,p.runtimeCheck!=nil})
}
