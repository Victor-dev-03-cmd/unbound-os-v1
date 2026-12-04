package main

import (
 "io"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestRuntimeCheckRequests(t *testing.T){
 d:=newRuntimeDiagnostic("127.0.0.1:7074","test-token","/unused")
 calls:=0;d.run=func()runtimeCheckResult{calls++;return runtimeCheckResult{Status:"CHECK",Stderr:"<script>bad</script>"}}
 for _,tc:=range []struct{method,host,path,origin,body string;code,calls int}{
  {"GET",d.host,"/runtime-check","","",200,0},
  {"GET","other.test","/runtime-check","","",403,0},
  {"GET",d.host,"/runtime-check?source=x","","",400,0},
  {"PUT",d.host,"/runtime-check","","",405,0},
  {"POST",d.host,"/runtime-check","http://other.test","csrf=test-token",403,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=bad",403,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&source=bad",400,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&csrf=test-token",400,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token",200,1},
 }{
  req:=httptest.NewRequest(tc.method,"http://"+tc.host+tc.path,strings.NewReader(tc.body));req.Header.Set("Origin",tc.origin);req.Header.Set("Content-Type","application/x-www-form-urlencoded")
  w:=httptest.NewRecorder();d.ServeHTTP(w,req)
  if w.Code!=tc.code||calls!=tc.calls||strings.Contains(w.Body.String(),"<script>")||w.Header().Get("Cache-Control")!="no-store"{t.Fatal(tc,w.Code,calls,w.Body.String())}
 }
 d.slot<-struct{}{};defer func(){<-d.slot}()
 req:=httptest.NewRequest("POST","http://"+d.host+"/runtime-check",strings.NewReader("csrf=test-token"));req.Header.Set("Origin","http://"+d.host);req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 w:=httptest.NewRecorder();d.ServeHTTP(w,req);if w.Code!=503||calls!=1{t.Fatal(w.Code,calls)}
}

func TestRuntimeCheckBinaryAndFixture(t *testing.T){
 bin:=filepath.Join(t.TempDir(),"runner")
 script:="#!/bin/sh\n[ \"$#\" = 2 ] && [ \"$1\" = --trusted ] && [ \"$2\" = python ] || exit 2\nIFS= read -r line\n[ \"$line\" = 'print(sum(range(1, 11)))' ] || exit 2\nprintf '%s\\n' '{\"status\":\"PASS\",\"stdout\":\"55\\n\",\"stderr\":\"\",\"service_inactive\":true}'\n"
 if err:=os.WriteFile(bin,[]byte(script),0700);err!=nil{t.Fatal(err)}
 if got,err:=runtimeCheckBinary(bin);err!=nil||got!=bin{t.Fatal(got,err)}
 if r:=runRuntimeCheck(bin);r.Status!="PASS"||r.Stdout!="55\n"||!r.ServiceInactive{t.Fatal(r)}
 if err:=os.Chmod(bin,0777);err!=nil{t.Fatal(err)}
 if _,err:=runtimeCheckBinary(bin);err==nil{t.Fatal("public writable runner accepted")}
 if _,err:=runtimeCheckBinary("relative");err==nil{t.Fatal("relative path accepted")}
 if err:=os.Chmod(bin,0700);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(bin,[]byte("#!/bin/sh\nprintf '%s\\n' '{\"status\":\"PASS\",\"stdout\":\"55\\n\",\"stderr\":\"\",\"service_inactive\":false}'\n"),0700);err!=nil{t.Fatal(err)}
 if r:=runRuntimeCheck(bin);r.Status=="PASS"{t.Fatal("unverified cleanup accepted")}
}

func TestRuntimeCheckOutputBound(t *testing.T){
 var b diagnosticBuffer
 if _,err:=b.Write(make([]byte,diagnosticOutputLimit));err!=nil{t.Fatal(err)}
 if _,err:=b.Write([]byte("x"));err==nil||!b.overflow||b.buf.Len()!=diagnosticOutputLimit{t.Fatal("output limit not enforced")}
 var copied diagnosticBuffer
 if _,err:=io.Copy(&copied,io.LimitReader(strings.NewReader(strings.Repeat("x",diagnosticOutputLimit+1)),diagnosticOutputLimit+1));err==nil||!copied.overflow||copied.buf.Len()>diagnosticOutputLimit{t.Fatal("copy bypassed output limit")}
}
