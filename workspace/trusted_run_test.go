package main

import (
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "regexp"
 "testing"
)

func TestTrustedRunRequests(t *testing.T){
 d:=&trustedProjectRunner{host:"127.0.0.1:7074",csrf:"test-token",slot:make(chan struct{},1)}
 snapshot:=trustedSnapshot{"Project","print('<script>')","rev1"};calls:=0
 d.load=func(id int64,file string)(trustedSnapshot,int){if id!=1{return trustedSnapshot{},404};return snapshot,200}
 d.run=func(id,source string)runtimeCheckResult{calls++;if id!="python"||source!=snapshot.Source{t.Fatal(id,source)};return runtimeCheckResult{Status:"PASS",Stdout:"<script>"}}
 call:=func(method,path,origin,body string)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,"http://"+d.host+path,strings.NewReader(body));r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/x-www-form-urlencoded");w:=httptest.NewRecorder();d.ServeHTTP(w,r);return w}
 path:="/trusted-run?id=1&file=main.py";origin:="http://"+d.host;valid:="csrf=test-token&revision=rev1&confirm=trusted&run_token=placeholder"
 for _,tc:=range []struct{method,path,origin,body string;code int}{
  {"GET",path,"","",200},{"GET","/trusted-run?id=2&file=main.py","","",404},
  {"GET","/trusted-run?id=1&file=../x.py","","",400},{"GET","/trusted-run?id=1&file=main.html","","",400},
  {"GET",path+"&file=x.py","","",400},{"GET",path+"&adapter=sh","","",400},
  {"POST",path,"http://evil.test",valid,403},{"POST",path,origin,"csrf=bad&revision=rev1&confirm=trusted&run_token=x",403},
  {"POST",path,origin,"csrf=test-token&revision=rev1",400},{"POST",path,origin,valid+"&source=bad",400},
  {"POST",path,origin,valid+"&confirm=trusted",400},{"POST",path,origin,"csrf=test-token&revision=old&confirm=trusted&run_token=x",409},
 }{w:=call(tc.method,tc.path,tc.origin,tc.body);if w.Code!=tc.code||calls!=0||strings.Contains(w.Body.String(),"<script>"){t.Fatal(tc,w.Code,calls,w.Body.String())}}
 review:=call("GET",path,"","");token:=reviewToken(t,review);valid="csrf=test-token&revision=rev1&confirm=trusted&run_token="+token
 d.slot<-struct{}{};w:=call("POST",path,origin,valid);<-d.slot;if w.Code!=503||calls!=0{t.Fatal(w.Code,calls)}
 w=call("POST",path,origin,valid);if w.Code!=200||calls!=1||strings.Contains(w.Body.String(),"<script>"){t.Fatal(w.Code,calls,w.Body.String())}
 if w=call("POST",path,origin,valid);w.Code!=409||calls!=1{t.Fatal("replay accepted",w.Code,calls)}
 snapshot.Revision="new";w=call("POST",path,origin,valid);if w.Code!=409||calls!=1{t.Fatal(w.Code,calls)}
}

func TestTrustedAdapterAndOutput(t *testing.T){
 for file,want:=range map[string]string{"main.py":"python","main.js":"quickjs","main.c":"tcc","main.cpp":"cpp","main.ts":"typescript","main.sql":"sql","main.rs":"rust","main.go":"go","Main.java":"java","main.php":"php","x.h":"","x.tsx":"","x.mjs":"","../x.py":""}{if got:=trustedAdapter(file);got!=want{t.Fatal(file,got,want)}}
 bin:=filepath.Join(t.TempDir(),"runner")
 script:="#!/bin/sh\n[ \"$#\" = 2 ] && [ \"$1\" = --trusted ] && [ \"$2\" = python ] || exit 2\nIFS= read -r line\n[ \"$line\" = 'print(123)' ] || exit 2\nprintf '%s\\n' '{\"status\":\"PASS\",\"stdout\":\"123\\n\",\"stderr\":\"\",\"service_inactive\":true}'\n"
 if err:=os.WriteFile(bin,[]byte(script),0700);err!=nil{t.Fatal(err)}
 if r:=runRuntimeSource(bin,"python","print(123)\n");r.Status!="PASS"||r.Stdout!="123\n"||!r.ServiceInactive{t.Fatal(r)}
 if r:=runRuntimeSource(bin,"sh","anything");r.Status!="CHECK"{t.Fatal(r)}
}

func reviewToken(t *testing.T,w *httptest.ResponseRecorder)string{
 t.Helper()
 m:=regexp.MustCompile("name=\"run_token\" value=\"([0-9a-f]{64})\"").FindStringSubmatch(w.Body.String())
 if w.Code!=200||len(m)!=2{t.Fatal("missing review token",w.Code,w.Body.String())}
 return m[1]
}
