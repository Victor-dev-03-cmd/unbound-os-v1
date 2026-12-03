package main

import (
 "net/http/httptest"
 "strings"
 "testing"
)
func TestStaticPreview(t *testing.T){
 source:=`<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"><title>UNBOUND</title></head><body><h1 style="color: teal">Welcome &amp; தமிழ்</h1><p>Knowledge belongs to humanity.</p><br><script>alert(1)</script><a href="https://example.test">link</a><img src="https://example.test/pixel" onerror="alert(1)"><form action="/projects"><input name="x"></form><meta http-equiv="refresh" content="0;url=https://example.test"><iframe src="https://example.test"></iframe><svg><script>alert(2)</script></svg></body></html>`
 got,err:=staticPreview(source);if err!=nil{t.Fatal(err)}
 for _,want:=range []string{`<h1 style="color: teal">Welcome &amp; தமிழ்</h1>`,`<p>Knowledge belongs to humanity.</p>`,`<br>`}{if !strings.Contains(got,want){t.Fatal(got)}}
 for _,bad:=range []string{"<script","alert(","href=","src=","<form","<input","http-equiv","<iframe","<svg","example.test"}{if strings.Contains(got,bad){t.Fatal(bad,got)}}
}
func TestPreviewAttributeEscaping(t *testing.T){
 got,err:=staticPreview(`<p style='color:red" onmouseover="x' onclick="x">&lt;script&gt;</p>`);if err!=nil{t.Fatal(err)};if strings.Contains(got,`" onmouseover="`)||strings.Contains(got,` onclick=`)||!strings.Contains(got,"&lt;script&gt;"){t.Fatal(got)}
}
func TestPreviewRoutes(t *testing.T){
 p,err:=newProjects("127.0.0.1:7074",&memoryProjects{rows:[]project{{1,"Test"}}});if err!=nil{t.Fatal(err)};p.sourceRoot=testRoot(t)
 call:=func(method,host,path string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();p.preview(w,httptest.NewRequest(method,"http://"+host+path,nil));return w}
 host:=p.host;if w:=call("GET",host,"/preview?id=1");w.Code!=409{t.Fatal(w.Code)}
 if err=saveSource(p.sourceRoot,1,"new","<h1>Hello</h1>");err!=nil{t.Fatal(err)}
 for _,v:=range []struct{method,host,path string;status int}{{"GET",host,"/preview?id=1",200},{"GET",host,"/preview-content?id=1",200},{"POST",host,"/preview-content?id=1",405},{"GET","evil.test","/preview?id=1",403},{"GET",host,"/preview?id=2",404},{"GET",host,"/preview?id=../1",400}}{w:=call(v.method,v.host,v.path);if w.Code!=v.status{t.Fatal(v,w.Code,w.Body.String())};if v.status==200{if strings.Contains(v.path,"content"){if w.Header().Get("Content-Security-Policy")!=previewPolicy||!strings.Contains(w.Body.String(),"<h1>Hello</h1>"){t.Fatal(w.Body.String())}}else if !strings.Contains(w.Body.String(),`sandbox=""`){t.Fatal(w.Body.String())}}}
}

func TestStaticButtonPreview(t *testing.T){
 source:=`<form action="/projects"><button type="submit" formaction="/projects" onclick="alert(1)" name="x" value="y" style="color: teal">Ok</button><button>cancel</button></form>`
 got,err:=staticPreview(source);if err!=nil{t.Fatal(err)}
 for _,want:=range []string{`<button type="button" disabled style="color: teal">Ok</button>`,`<button type="button" disabled>cancel</button>`}{if !strings.Contains(got,want){t.Fatal(got)}}
 for _,bad:=range []string{"<form","formaction=","onclick=","name=","value=","type=\"submit\""}{if strings.Contains(got,bad){t.Fatal(bad,got)}}
}
