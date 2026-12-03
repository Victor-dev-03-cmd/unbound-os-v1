package main

import (
 "errors"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestKitPlans(t *testing.T){
 rows,err:=plans(func(name string)(string,error){if name=="python3"{return "/usr/bin/python3",nil};return "",errors.New("missing")});if err!=nil||len(rows)!=12{t.Fatal(rows,err)}
 for _,row:=range rows{switch row.Name{case "Python":if row.Status!="Candidate tools found; compatibility unverified"||row.Simulation!="apt-get -s install --no-install-recommends python3 python3-venv"{t.Fatal(row)};case "Rust":if !strings.Contains(row.Status,"missing")||!strings.HasSuffix(row.Simulation,"rustc cargo"){t.Fatal(row)};case "HTML","CSS":if row.Simulation!=""{t.Fatal(row)}}}
}
func TestKitMapping(t *testing.T){old:=kitPackages["python"];defer func(){kitPackages["python"]=old}();kitPackages["python"]=[]string{"--unsafe"};if _,err:=plans(func(string)(string,error){return "",nil});err==nil{t.Fatal("option accepted")}}
func TestKitRoutes(t *testing.T){p,err:=newProjects("127.0.0.1:7074",&memoryProjects{});if err!=nil{t.Fatal(err)};h:=projectRoutes(nil,p);for _,v:=range []struct{method,host string;status int}{{"GET",p.host,200},{"POST",p.host,405},{"GET","evil.test",403}}{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(v.method,"http://"+v.host+"/kits",nil));if w.Code!=v.status{t.Fatal(v,w.Code)};if v.status==200&&(!strings.Contains(w.Body.String(),"apt-get -s install")||!strings.Contains(w.Body.String(),"Not a package installer")){t.Fatal(w.Body.String())}}}
