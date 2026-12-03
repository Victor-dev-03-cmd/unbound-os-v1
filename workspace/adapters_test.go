package main

import (
 "errors"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestAdapterRegistry(t *testing.T){
 if err:=validateAdapters(languageAdapters);err!=nil{t.Fatal(err)}
 bad:=append(append([]languageAdapter{},languageAdapters...),languageAdapter{"other","Other","Terminal",[]string{".py"},nil})
 if validateAdapters(bad)==nil{t.Fatal("duplicate extension accepted")}
 bad=append(append([]languageAdapter{},languageAdapters...),languageAdapters[0]);if validateAdapters(bad)==nil{t.Fatal("duplicate ID accepted")}
 for file,want:=range map[string]string{"index.html":"HTML","main.PY":"Python","main.rs":"Rust","main.cpp":"C++","app.js":"JavaScript","unknown.xyz":"Plain text / unregistered language"}{if got:=detectLanguage(file);got!=want{t.Fatal(file,got,want)}}
}
func TestAdapterDiscovery(t *testing.T){
 rows:=discoverAdapters(func(name string)(string,error){switch name{case "python3":return "/usr/bin/python3",nil;case "rustc":return "relative/rustc",nil;default:return "",errors.New("missing")}})
 for _,row:=range rows{for _,tool:=range row.Tools{if tool.Found!=(tool.Name=="python3"){t.Fatal(tool)}}}
}
func TestLanguagePage(t *testing.T){
 p,err:=newProjects("127.0.0.1:7074",&memoryProjects{});if err!=nil{t.Fatal(err)}
 for _,v:=range []struct{method,host string;status int}{{"GET",p.host,200},{"POST",p.host,405},{"GET","evil.test",403}}{w:=httptest.NewRecorder();p.languages(w,httptest.NewRequest(v.method,"http://"+v.host+"/languages",nil));if w.Code!=v.status{t.Fatal(v,w.Code)};if v.status==200&&(!strings.Contains(w.Body.String(),"Rust")||!strings.Contains(w.Body.String(),"No automatic installation or execution")){t.Fatal(w.Body.String())}}
}
