package main

import (
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"
 "unbound.local/runtime/projectbundle"
)

func TestCompiledProjectReview(t *testing.T){
 p,err:=newProjects("127.0.0.1:7074",&memoryProjects{rows:[]project{{1,"compiled test"}}});if err!=nil{t.Fatal(err)}
 p.sourceRoot=testRoot(t)
 for name,body:=range map[string]string{"main.c":"int main(void){return 0;}","helper.c":"int value(void){return 48;}","helper.h":"int value(void);","main.cpp":"int main(){return 0;}","other.hpp":"// C++ header","main.py":"ignored"}{if err=saveNamed(p.sourceRoot,1,name,"new",body);err!=nil{t.Fatal(err)}}
 p.runtimeCheck=newRuntimeDiagnostic(p.host,p.csrf,"/unused")
 p.projectRun=newPythonProjectRunner(p,"/unused")
 calls:=0
 p.projectRun.run=func(b projectbundle.Bundle)runtimeCheckResult{
  calls++
  if b.Entry!="main.c"||b.Input!="7\n"||len(b.Files)!=3{t.Fatal(b)}
  return runtimeCheckResult{Status:"PASS",Stdout:"55\n",ServiceInactive:true}
 }
 h:=projectRoutes(http.NotFoundHandler(),p)
 call:=func(method,path string,form url.Values)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"http://"+p.host+path,strings.NewReader(form.Encode()))
  if method=="POST"{r.Header.Set("Origin","http://"+p.host);r.Header.Set("Content-Type","application/x-www-form-urlencoded")}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 path:="/trusted-project?id=1&file=main.c"
 review:=func()url.Values{
  w:=call("GET",path,nil)
  for _,v:=range []string{"Trusted C project","helper.c","helper.h","exactly one main()"}{if !strings.Contains(w.Body.String(),v){t.Fatal(v,w.Code,w.Body.String())}}
  if strings.Contains(w.Body.String(),"main.cpp")||strings.Contains(w.Body.String(),"main.py")||strings.Contains(w.Body.String(),"other.hpp"){t.Fatal("unrelated source included")}
  _,b,status:=p.loadPythonProject(1,"main.c");if status!=200{t.Fatal(status)}
  rev,err:=projectbundle.Revision(b);if err!=nil{t.Fatal(err)}
  return url.Values{"csrf":{p.csrf},"revision":{rev},"run_token":{reviewToken(t,w)},"confirm":{"trusted"},"input":{"7\n"}}
 }
 form:=review()
 _,old,err:=readNamed(p.sourceRoot,1,"helper.h");if err!=nil{t.Fatal(err)}
 if err=saveNamed(p.sourceRoot,1,"helper.h",old,"int value(void); // revised");err!=nil{t.Fatal(err)}
 if w:=call("POST",path,form);w.Code!=409||calls!=0{t.Fatal(w.Code,calls)}
 form=review();if w:=call("POST",path,form);w.Code!=200||calls!=1||!strings.Contains(w.Body.String(),"55"){t.Fatal(w.Code,calls,w.Body.String())}
 if w:=call("POST",path,form);w.Code!=409||calls!=1{t.Fatal(w.Code,calls)}
 _,b,status:=p.loadPythonProject(1,"main.cpp");if status!=200||len(b.Files)!=3||projectbundle.Adapter(b.Entry)!="cpp-project"{t.Fatal(status,b)}
 if w:=call("GET","/trusted-project?id=1&file=helper.h",nil);w.Code!=400{t.Fatal(w.Code)}
}
