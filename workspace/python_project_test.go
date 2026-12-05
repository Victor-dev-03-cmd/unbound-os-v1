package main

import (
 "net/http/httptest"
 "net/url"
 "regexp"
 "strings"
 "testing"
 "unbound.local/runtime/projectbundle"
)

func TestPythonProjectRequests(t *testing.T){
 b:=projectbundle.Bundle{Entry:"main.py",Files:[]projectbundle.File{{Name:"main.py",Source:"import helper; print(helper.x + int(input()))"},{Name:"helper.py",Source:"x=48 # <script>"}}}
 d:=&pythonProjectRunner{host:"127.0.0.1:7074",csrf:"token",slot:make(chan struct{},1)}
 d.load=func(id int64,file string)(string,projectbundle.Bundle,int){if id!=1{return "",projectbundle.Bundle{},404};return "test",b,200}
 calls:=0;d.run=func(got projectbundle.Bundle)runtimeCheckResult{calls++;if got.Input!="7\n"||got.Files[1].Source!=b.Files[1].Source{t.Fatal(got)};return runtimeCheckResult{Status:"PASS",Stdout:"55\n",ServiceInactive:true}}
 path:="/trusted-project?id=1&file=main.py"
 call:=func(method,path,origin string,form url.Values)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,"http://"+d.host+path,strings.NewReader(form.Encode()));r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/x-www-form-urlencoded");w:=httptest.NewRecorder();d.ServeHTTP(w,r);return w}
 origin:="http://"+d.host
 review:=func()url.Values{w:=call("GET",path,"",nil);m:=regexp.MustCompile(`name="run_token" value="([0-9a-f]{64})"`).FindStringSubmatch(w.Body.String());rev,e:=projectbundle.Revision(b);if e!=nil||w.Code!=200||len(m)!=2||!strings.Contains(w.Body.String(),"main.py (entry point)")||!strings.Contains(w.Body.String(),"/trusted-project?id=1&amp;file=helper.py")||!strings.Contains(w.Body.String(),"input(7)")||!strings.Contains(w.Body.String(),"helper.py")||strings.Contains(w.Body.String(),"<script>"){t.Fatal(w.Code,w.Body.String())};return url.Values{"csrf":{"token"},"revision":{rev},"run_token":{m[1]},"confirm":{"trusted"},"input":{"7\r\n"}}}
 form:=review();b.Files[1].Source+="\n# changed";if w:=call("POST",path,origin,form);w.Code!=409||calls!=0{t.Fatal("stale module accepted",w.Code,calls)}
 form=review();if w:=call("POST",path,"http://evil.test",form);w.Code!=403{t.Fatal(w.Code)}
 form.Set("source","bad");if w:=call("POST",path,origin,form);w.Code!=400{t.Fatal(w.Code)};form.Del("source")
 form.Set("input",strings.Repeat("x",projectbundle.MaxInput+1));if w:=call("POST",path,origin,form);w.Code!=400{t.Fatal(w.Code)};form.Set("input","7\r\n")
 d.slot<-struct{}{};w:=call("POST",path,origin,form);<-d.slot;if w.Code!=503||calls!=0{t.Fatal(w.Code,calls)}
 if w:=call("POST",path,origin,form);w.Code!=200||calls!=1||!strings.Contains(w.Body.String(),"55")||strings.Contains(w.Body.String(),"name=\"run_token\""){t.Fatal(w.Code,calls,w.Body.String())}
 if w:=call("POST",path,origin,form);w.Code!=409||calls!=1{t.Fatal("replay",w.Code,calls)}
 if w:=call("GET","/trusted-project?id=1&file=../main.py","",nil);w.Code!=400{t.Fatal(w.Code)}
}
