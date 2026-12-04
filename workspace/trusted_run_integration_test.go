package main

import (
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Exercise the production routes, real private source files and real snapshot
// loader together. The project inventory and execution callback are test doubles.
func TestTrustedRunSavedFileIntegration(t *testing.T) {
 p,err:=newProjects("127.0.0.1:7074",&memoryProjects{rows:[]project{{1,"Integration test"}}})
 if err!=nil {t.Fatal(err)}
 p.sourceRoot=testRoot(t)
 h:=projectRoutes(http.NotFoundHandler(),p)
 call:=func(method,path string,form url.Values)*httptest.ResponseRecorder {
  t.Helper()
  r:=httptest.NewRequest(method,"http://"+p.host+path,strings.NewReader(form.Encode()))
  if method=="POST" {
   r.Header.Set("Origin","http://"+p.host)
   r.Header.Set("Content-Type","application/x-www-form-urlencoded")
  }
  w:=httptest.NewRecorder()
  h.ServeHTTP(w,r)
  return w
 }
 const editor="/files?id=1&file=main.py"
 const run="/trusted-run?id=1&file=main.py"
 save:=func(revision,source string) {
  t.Helper()
  w:=call("POST",editor,url.Values{"csrf":{p.csrf},"revision":{revision},"source":{source}})
  if w.Code!=303 {t.Fatal(w.Code,w.Body.String())}
 }
 token:=""
 confirm:=func(revision string)*httptest.ResponseRecorder {
  return call("POST",run,url.Values{"csrf":{p.csrf},"revision":{revision},"confirm":{"trusted"},"run_token":{token}})
 }
 save("new","print(42)\n")
 if w:=call("GET",run,nil);w.Code!=404 {t.Fatal("disabled route",w.Code)}
 if w:=call("GET",editor,nil);w.Code!=200||strings.Contains(w.Body.String(),"Review and run trusted saved file"){t.Fatal("disabled editor",w.Code)}
 p.runtimeCheck=newRuntimeDiagnostic(p.host,p.csrf,"/unused")
 calls:=0
 p.trustedRun=&trustedProjectRunner{host:p.host,csrf:p.csrf,slot:p.runtimeCheck.slot,load:p.loadTrustedSnapshot,run:func(adapter,source string)runtimeCheckResult{
  calls++
  if adapter!="python"||source!="print(43)\n"{t.Fatal("unexpected execution",adapter,source)}
  return runtimeCheckResult{Status:"PASS",Stdout:"43\n",ServiceInactive:true}
 }}
 // Rebuild the router with the enabled configuration.
 h=projectRoutes(http.NotFoundHandler(),p)
 if w:=call("GET",editor,nil);w.Code!=200||!strings.Contains(w.Body.String(),"Review and run trusted saved file"){t.Fatal("missing editor link",w.Code)}
 _,oldRevision,err:=readNamed(p.sourceRoot,1,"main.py");if err!=nil{t.Fatal(err)}
 review:=call("GET",run,nil);if review.Code!=200||!strings.Contains(review.Body.String(),oldRevision)||calls!=0{t.Fatal("review",review.Code,calls)};token=reviewToken(t,review)
 save(oldRevision,"print(43)\n")
 if w:=confirm(oldRevision);w.Code!=409||calls!=0{t.Fatal("stale review accepted",w.Code,calls)}
 _,revision,err:=readNamed(p.sourceRoot,1,"main.py");if err!=nil||revision==oldRevision{t.Fatal("revision",err)}
 p.runtimeCheck.slot<-struct{}{}
 w:=confirm(revision)
 <-p.runtimeCheck.slot
 if w.Code!=503||calls!=0{t.Fatal("shared slot bypassed",w.Code,calls)}
 if w:=call("GET",run,nil);w.Code!=200||!strings.Contains(w.Body.String(),revision)||calls!=0{t.Fatal("new review",w.Code,calls)}
 token=reviewToken(t,call("GET",run,nil))
 if w:=confirm(revision);w.Code!=200||!strings.Contains(w.Body.String(),"43")||!strings.Contains(w.Body.String(),"Service inactive verified: true")||calls!=1{t.Fatal("execution",w.Code,calls,w.Body.String())}
 if w:=confirm(revision);w.Code!=409||calls!=1{t.Fatal("replayed execution",w.Code,calls)}
 source,after,err:=readNamed(p.sourceRoot,1,"main.py")
 if err!=nil||after!=revision||source!="print(43)\n"{t.Fatal("execution changed source",err)}
 if w:=call("GET","/trusted-run?id=1&file=missing.py",nil);w.Code!=409||calls!=1{t.Fatal("unsaved source accepted",w.Code)}
 if w:=call("GET","/trusted-run?id=2&file=main.py",nil);w.Code!=404||calls!=1{t.Fatal("missing project accepted",w.Code)}
 dir,err:=sourceDir(p.sourceRoot,1,false);if err!=nil{t.Fatal(err)}
 if err=os.Symlink(filepath.Join(dir,"main.py"),filepath.Join(dir,"linked.py"));err!=nil{t.Fatal(err)}
 if w:=call("GET","/trusted-run?id=1&file=linked.py",nil);w.Code!=503||calls!=1{t.Fatal("symlink accepted",w.Code)}
}
