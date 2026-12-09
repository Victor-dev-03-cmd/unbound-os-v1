package main

import (
 "os"
 "path/filepath"
 "testing"
 "unbound.local/runtime/projectbundle"
)

func TestStageCompiledProject(t *testing.T){
 b:=projectbundle.Bundle{Entry:"main.c",Files:[]projectbundle.File{{Name:"main.c",Source:"int main(void){return 0;}"},{Name:"helper.h",Source:"int value(void);"}},Input:"7\n"}
 dir:=t.TempDir()
 if err:=stageProject(dir,b);err!=nil{t.Fatal(err)}
 for _,f:=range b.Files{path:=filepath.Join(dir,"project",f.Name);got,err:=os.ReadFile(path);if err!=nil||string(got)!=f.Source{t.Fatal(path,err)};info,err:=os.Stat(path);if err!=nil||info.Mode().Perm()!=0600{t.Fatal(path,err)}}
 if stagePythonProject(t.TempDir(),b)==nil{t.Fatal("compiled bundle accepted by Python staging")}
}
