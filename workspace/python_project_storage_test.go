package main

import (
 "testing"
 "unbound.local/runtime/projectbundle"
)

func TestPythonProjectStorage(t *testing.T){
 p,err:=newProjects("127.0.0.1:7074",&memoryProjects{rows:[]project{{1,"test"}}});if err!=nil{t.Fatal(err)}
 p.sourceRoot=testRoot(t)
 for name,body:=range map[string]string{"main.py":"import helper","helper.py":"x=48","index.html":"not included"}{if err=saveNamed(p.sourceRoot,1,name,"new",body);err!=nil{t.Fatal(err)}}
 name,b,status:=p.loadPythonProject(1,"main.py");if status!=200||name!="test"||len(b.Files)!=2{t.Fatal(name,b,status)}
 rev,err:=projectbundle.Revision(b);if err!=nil{t.Fatal(err)}
 _,old,err:=readNamed(p.sourceRoot,1,"helper.py");if err!=nil{t.Fatal(err)}
 if err=saveNamed(p.sourceRoot,1,"helper.py",old,"x=49");err!=nil{t.Fatal(err)}
 _,b,status=p.loadPythonProject(1,"main.py");next,err:=projectbundle.Revision(b);if err!=nil||status!=200||next==rev{t.Fatal(status,next,err)}
 if _,_,status=p.loadPythonProject(1,"missing.py");status!=409{t.Fatal(status)}
 if _,_,status=p.loadPythonProject(2,"main.py");status!=404{t.Fatal(status)}
}
