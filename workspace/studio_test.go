package main

import (
 "errors"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func testRoot(t *testing.T) string { t.Helper(); dir:=t.TempDir(); if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)};return filepath.Join(dir,"studio") }
func TestSourcePersistence(t *testing.T){
 root:=testRoot(t)
 body,rev,err:=readSource(root,1);if err!=nil||body!=starter||rev!="new"{t.Fatal(err,rev)}
 if err=saveSource(root,1,rev,"தமிழ் <script>alert(1)</script>");err!=nil{t.Fatal(err)}
 body,rev,err=readSource(root,1);if err!=nil||body!="தமிழ் <script>alert(1)</script>"||rev=="new"{t.Fatal(err,body)}
 if !errors.Is(saveSource(root,1,"new","overwrite"),errConflict){t.Fatal("stale save accepted")}
 info,err:=os.Stat(filepath.Join(root,"1","index.html"));if err!=nil||info.Mode().Perm()!=0600{t.Fatal(err)}
}
func TestSourceUnsafePath(t *testing.T){
 root:=testRoot(t);if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 if err:=os.Symlink(t.TempDir(),filepath.Join(root,"1"));err!=nil{t.Fatal(err)}
 if err:=saveSource(root,1,"new","bad");err==nil{t.Fatal("symlink directory accepted")}
 dir,err:=sourceDir(root,2,true);if err!=nil{t.Fatal(err)};if err=os.Symlink(filepath.Join(root,"missing"),filepath.Join(dir,"index.html"));err!=nil{t.Fatal(err)}
 if _,_,err=readSource(root,2);err==nil{t.Fatal("symlink file accepted")}
}
func TestStudioRoutes(t *testing.T){
 p,err:=newProjects("127.0.0.1:7074",&memoryProjects{rows:[]project{{1,"Test"}}});if err!=nil{t.Fatal(err)};p.sourceRoot=testRoot(t)
 call:=func(method,id,origin,csrf,rev,src string)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,"http://"+p.host+"/studio?id="+id,strings.NewReader(url.Values{"csrf":{csrf},"revision":{rev},"source":{src}}.Encode()));r.Header.Set("Content-Type","application/x-www-form-urlencoded");r.Header.Set("Origin",origin);w:=httptest.NewRecorder();p.studio(w,r);return w}
 origin:="http://"+p.host
 for _,v:=range []struct{id,origin,csrf,source string;status int}{{"2",origin,p.csrf,"ok",404},{"../1",origin,p.csrf,"ok",400},{"1","http://evil.test",p.csrf,"ok",403},{"1",origin,"wrong","ok",403},{"1",origin,p.csrf,strings.Repeat("x",sourceLimit+1),400},{"1",origin,p.csrf,"</textarea><script>alert(1)</script>",303}}{if w:=call("POST",v.id,v.origin,v.csrf,"new",v.source);w.Code!=v.status{t.Fatal(v.status,w.Code,w.Body.String())}}
 w:=call("GET","1","","","","");if w.Code!=200||strings.Contains(w.Body.String(),"<script>")||!strings.Contains(w.Body.String(),"&lt;/textarea&gt;"){t.Fatal(w.Code,w.Body.String())}
}
