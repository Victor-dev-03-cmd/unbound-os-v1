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
 calls:=0;d.run=func(id string)runtimeCheckResult{calls++;if id!="python"{t.Fatal(id)};return runtimeCheckResult{Status:"CHECK",Stderr:"<script>bad</script>"}}
 for _,tc:=range []struct{method,host,path,origin,body string;code,calls int}{
  {"GET",d.host,"/runtime-check","","",200,0},
  {"GET","other.test","/runtime-check","","",403,0},
  {"GET",d.host,"/runtime-check?source=x","","",400,0},
  {"PUT",d.host,"/runtime-check","","",405,0},
  {"POST",d.host,"/runtime-check","http://other.test","csrf=test-token&language=python",403,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=bad&language=python",403,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&language=python&source=bad",400,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&language=python&csrf=test-token",400,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&language=sh",400,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&language=python&language=go",400,0},
  {"POST",d.host,"/runtime-check","http://"+d.host,"csrf=test-token&language=python",200,1},
 }{
  req:=httptest.NewRequest(tc.method,"http://"+tc.host+tc.path,strings.NewReader(tc.body));req.Header.Set("Origin",tc.origin);req.Header.Set("Content-Type","application/x-www-form-urlencoded")
  w:=httptest.NewRecorder();d.ServeHTTP(w,req)
  if w.Code!=tc.code||calls!=tc.calls||strings.Contains(w.Body.String(),"<script>")||w.Header().Get("Cache-Control")!="no-store"{t.Fatal(tc,w.Code,calls,w.Body.String())}
 }
 d.slot<-struct{}{};defer func(){<-d.slot}()
 req:=httptest.NewRequest("POST","http://"+d.host+"/runtime-check",strings.NewReader("csrf=test-token&language=python"));req.Header.Set("Origin","http://"+d.host);req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 w:=httptest.NewRecorder();d.ServeHTTP(w,req);if w.Code!=503||calls!=1{t.Fatal(w.Code,calls)}
}

func TestRuntimeCheckBinaryAndFixture(t *testing.T){
 bin:=filepath.Join(t.TempDir(),"runner")
 script:="#!/bin/sh\n[ \"$#\" = 2 ] && [ \"$1\" = --trusted ] && [ \"$2\" = python ] || exit 2\nIFS= read -r line\n[ \"$line\" = 'print(sum(range(1, 11)))' ] || exit 2\nprintf '%s\\n' '{\"status\":\"PASS\",\"stdout\":\"55\\n\",\"stderr\":\"\",\"service_inactive\":true}'\n"
 if err:=os.WriteFile(bin,[]byte(script),0700);err!=nil{t.Fatal(err)}
 if got,err:=runtimeCheckBinary(bin);err!=nil||got!=bin{t.Fatal(got,err)}
 if r:=runRuntimeCheck(bin,"python");r.Status!="PASS"||r.Stdout!="55\n"||!r.ServiceInactive{t.Fatal(r)}
 if err:=os.Chmod(bin,0777);err!=nil{t.Fatal(err)}
 if _,err:=runtimeCheckBinary(bin);err==nil{t.Fatal("public writable runner accepted")}
 if _,err:=runtimeCheckBinary("relative");err==nil{t.Fatal("relative path accepted")}
 if err:=os.Chmod(bin,0700);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(bin,[]byte("#!/bin/sh\nprintf '%s\\n' '{\"status\":\"PASS\",\"stdout\":\"55\\n\",\"stderr\":\"\",\"service_inactive\":false}'\n"),0700);err!=nil{t.Fatal(err)}
 if r:=runRuntimeCheck(bin,"python");r.Status=="PASS"{t.Fatal("unverified cleanup accepted")}
}

func TestRuntimeCheckOutputBound(t *testing.T){
 var b diagnosticBuffer
 if _,err:=b.Write(make([]byte,diagnosticOutputLimit));err!=nil{t.Fatal(err)}
 if _,err:=b.Write([]byte("x"));err==nil||!b.overflow||b.buf.Len()!=diagnosticOutputLimit{t.Fatal("output limit not enforced")}
 var copied diagnosticBuffer
 if _,err:=io.Copy(&copied,io.LimitReader(strings.NewReader(strings.Repeat("x",diagnosticOutputLimit+1)),diagnosticOutputLimit+1));err==nil||!copied.overflow||copied.buf.Len()>diagnosticOutputLimit{t.Fatal("copy bypassed output limit")}
}

func TestRuntimeSamplesDispatch(t *testing.T){
 if len(runtimeSamples)!=10{t.Fatal("fixture count")}
 seen:=map[string]bool{}
 bin:=filepath.Join(t.TempDir(),"runner")
 script:="#!/bin/sh\n[ \"$#\" = 2 ] && [ \"$1\" = --trusted ] && [ \"$2\" = \"$(cat \"$0.language\")\" ] || exit 2\ncmp -s \"$0.expected\" - || exit 2\nprintf '%s\\n' '{\"status\":\"PASS\",\"stdout\":\"55\\n\",\"stderr\":\"\",\"service_inactive\":true}'\n"
 if err:=os.WriteFile(bin,[]byte(script),0700);err!=nil{t.Fatal(err)}
 for _,s:=range runtimeSamples {
  if seen[s.ID]||s.Source==""||s.Name==""{t.Fatal(s)};seen[s.ID]=true
  if err:=os.WriteFile(bin+".language",[]byte(s.ID),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(bin+".expected",[]byte(s.Source),0600);err!=nil{t.Fatal(err)}
  if r:=runRuntimeCheck(bin,s.ID);r.Status!="PASS"||r.Stdout!="55\n"{t.Fatal(s.ID,r)}
 }
 if r:=runRuntimeCheck("/nonexistent","sh");r.Status!="CHECK"||r.Detail!="Unknown fixed fixture."{t.Fatal(r)}
}
