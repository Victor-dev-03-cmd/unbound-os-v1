package main

import (
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestRoutes(t *testing.T){
 h:=handler("127.0.0.1:7074",report{Cards:[]card{{"Core","PASS","<script>"}}})
 for _,v:=range []struct{method,host,path string; status int}{{"GET","127.0.0.1:7074","/",200},{"GET","127.0.0.1:7074","/api/v1/status",200},{"HEAD","127.0.0.1:7074","/",200},{"POST","127.0.0.1:7074","/",405},{"GET","other.test","/",403},{"GET","127.0.0.1:7074","/missing",404}}{
  w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(v.method,"http://"+v.host+v.path,nil));if w.Code!=v.status||w.Header().Get("Cache-Control")!="no-store"||strings.Contains(w.Body.String(),"<script>"){t.Fatal(v,w.Code,w.Body.String())};if v.method=="HEAD"&&w.Body.Len()!=0{t.Fatal("HEAD body")}
 }
}
func TestToken(t *testing.T){p:=filepath.Join(t.TempDir(),"token");v:=strings.Repeat("ab",32);if e:=os.WriteFile(p,[]byte(v),0600);e!=nil{t.Fatal(e)};if got,e:=token(p);e!=nil||got!=v{t.Fatal("valid rejected")};if e:=os.Chmod(p,0644);e!=nil{t.Fatal(e)};if _,e:=token(p);e==nil{t.Fatal("public token accepted")}}
func TestNoRedirect(t *testing.T){s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,"http://example.test/",302)}));defer s.Close();c:=client();defer c.CloseIdleConnections();r,e:=c.Get(s.URL);if e!=nil{t.Fatal(e)};defer r.Body.Close();if r.StatusCode!=302{t.Fatal(r.StatusCode)}}
