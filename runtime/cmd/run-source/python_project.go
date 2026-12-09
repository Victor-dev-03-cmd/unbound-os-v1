package main

import (
 "fmt"
 "os"
 "path/filepath"
 "unbound.local/runtime/projectbundle"
)

func stagePythonProject(dir string,b projectbundle.Bundle)error{
 if projectbundle.Adapter(b.Entry)!="python-project"{return fmt.Errorf("not a Python project")};return stageProject(dir,b)
}

func stageProject(dir string,b projectbundle.Bundle)error{
 if err:=projectbundle.Validate(b);err!=nil{return err}
 project:=filepath.Join(dir,"project")
 if err:=os.Mkdir(project,0700);err!=nil{return err}
 for _,f:=range b.Files{if err:=os.WriteFile(filepath.Join(project,f.Name),[]byte(f.Source),0600);err!=nil{return err}}
 if err:=os.WriteFile(filepath.Join(dir,"entry"),[]byte(b.Entry),0600);err!=nil{return err}
 return os.WriteFile(filepath.Join(dir,"stdin"),[]byte(b.Input),0600)
}

const pythonProjectVerifier = `elif sys.argv[7] in ('python-project','python-interactive'):
    entry = open('/source/entry', encoding='utf-8').read()
    if sys.argv[7] == 'python-project':
        with open('/source/stdin','rb') as f: os.dup2(f.fileno(),0)
    bootstrap = "import runpy, sys; entry=sys.argv[1]; sys.argv=[entry]; sys.path.insert(0,'/source/project'); runpy.run_path(entry,run_name='__main__')"
    os.execv('/usr/bin/python3',['python3','-I','-S','-B','-u','-X','utf8','-c',bootstrap,'/source/project/'+entry])
`
