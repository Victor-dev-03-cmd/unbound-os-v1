package main

import (
 "errors"
 "fmt"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"
)
func TestNamedFiles(t *testing.T){
 root:=testRoot(t)
 for _,name:=range []string{"index.html","main.py","main.rs","main.cpp","style.css","Makefile"}{if err:=saveNamed(root,1,name,"new","தமிழ் "+name);err!=nil{t.Fatal(err)};body,rev,err:=readNamed(root,1,name);if err!=nil||body!="தமிழ் "+name||rev=="new"{t.Fatal(name,body,err)}}
 if body,_,err:=readSource(root,1);err!=nil||body!="தமிழ் index.html"{t.Fatal(body,err)}
 if err:=saveNamed(root,1,"main.py","new","overwrite");!errors.Is(err,errConflict){t.Fatal(err)}
 for _,name:=range []string{"../escape","/tmp/x",".hidden","a..b","folder/main.py","bad\\name",""}{if err:=saveNamed(root,1,name,"new","x");err==nil{t.Fatal(name)}}
 if names,err:=listSources(root,1);err!=nil||len(names)!=6{t.Fatal(names,err)}
}
func TestFileQuota(t *testing.T){root:=testRoot(t);for i:=0;i<fileLimit;i++{if err:=saveNamed(root,1,fmt.Sprintf("f%d.py",i),"new","x");err!=nil{t.Fatal(err)}};if err:=saveNamed(root,1,"extra.py","new","x");!errors.Is(err,errFileLimit){t.Fatal(err)};if err:=saveNamed(root,2,"extra.py","new",strings.Repeat("x",sourceLimit+1));err==nil{t.Fatal("oversized source")}}
func TestFilesHTTP(t *testing.T){p,err:=newProjects("127.0.0.1:7074",&memoryProjects{rows:[]project{{1,"Test"}}});if err!=nil{t.Fatal(err)};p.sourceRoot=testRoot(t)
 call:=func(method,path,origin,csrf,rev,source string)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,"http://"+p.host+path,strings.NewReader(url.Values{"csrf":{csrf},"revision":{rev},"source":{source}}.Encode()));r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/x-www-form-urlencoded");w:=httptest.NewRecorder();p.files(w,r);return w}
 origin:="http://"+p.host
 if w:=call("POST","/files?id=1&file=main.py",origin,p.csrf,"new","print('<script>')");w.Code!=303{t.Fatal(w.Code,w.Body.String())}
 if w:=call("GET","/files?id=1&file=main.py","","","","");w.Code!=200||!strings.Contains(w.Body.String(),"main.py")||!strings.Contains(w.Body.String(),"&lt;script&gt;")||strings.Contains(w.Body.String(),"<script>"){t.Fatal(w.Code,w.Body.String())}
 for _,v:=range []struct{path,origin,csrf string;status int}{{"/files?id=1&file=../x",origin,p.csrf,400},{"/files?id=1&file=x.py","http://evil.test",p.csrf,403},{"/files?id=1&file=x.py",origin,"wrong",403},{"/files?id=2&file=x.py",origin,p.csrf,404}}{if w:=call("POST",v.path,v.origin,v.csrf,"new","x");w.Code!=v.status{t.Fatal(v,w.Code)}}
}
