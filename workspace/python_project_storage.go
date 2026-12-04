package main

import (
 "strings"
 "unbound.local/runtime/projectbundle"
)

func canPythonProject(file string)bool{return projectbundle.ValidName(file)}

func newPythonProjectRunner(p *projects,bin string)*pythonProjectRunner{
 return &pythonProjectRunner{host:p.host,csrf:p.csrf,slot:p.runtimeCheck.slot,load:p.loadPythonProject,run:func(b projectbundle.Bundle)runtimeCheckResult{
  raw,err:=projectbundle.Encode(b);if err!=nil{return runtimeCheckResult{Status:"CHECK",Detail:"Invalid project bundle."}}
  return runRuntimeSource(bin,"python-project",string(raw))
 }}
}

func (p *projects) loadPythonProject(id int64,entry string)(string,projectbundle.Bundle,int){
 b:=projectbundle.Bundle{Entry:entry}
 if !projectbundle.ValidName(entry){return "",b,400}
 select{case p.slot<-struct{}{}:defer func(){<-p.slot}();default:return "",b,503}
 rows,err:=p.store.list();if err!=nil{return "",b,503}
 name:="";for _,row:=range rows{if row.ID==id{name=row.Name;break}}
 if name==""{return "",b,404}
 files,err:=listSources(p.sourceRoot,id);if err!=nil{return "",b,503}
 total:=0
 for _,file:=range files{
  if !strings.HasSuffix(file,".py"){continue}
  if !projectbundle.ValidName(file)||len(b.Files)>=projectbundle.MaxFiles{return "",b,409}
  body,rev,err:=readNamed(p.sourceRoot,id,file);if err!=nil||rev=="new"{return "",b,503}
  total+=len(body);if total>projectbundle.MaxSource{return "",b,409}
  b.Files=append(b.Files,projectbundle.File{Name:file,Source:body})
 }
 if projectbundle.Validate(b)!=nil{return "",b,409}
 return name,b,200
}
