package projectbundle

import "testing"

func TestCompiledBundle(t *testing.T){
 for _,ext:=range []string{"c","cpp"}{
  b:=Bundle{Entry:"main."+ext,Files:[]File{{"main."+ext,"main"},{"helper."+ext,"helper"},{"helper.h","header"}},Input:"7\n"}
  rev,e:=Revision(b);if e!=nil{t.Fatal(e)}
  b.Files[2].Source="changed";next,e:=Revision(b);if e!=nil||rev==next{t.Fatal(next,e)}
  for _,name:=range []string{"../evil.h","other.py","-bad."+ext}{bad:=b;bad.Files=append([]File(nil),b.Files...);bad.Files[2].Name=name;if Validate(bad)==nil{t.Fatal(name)}}
 }
 if Adapter("helper.h")!=""||Adapter("../main.c")!=""||!Includes("main.cpp","helper.hpp")||Includes("main.cpp","helper.c")||Includes("main.c","helper.hpp"){t.Fatal("mode mismatch")}
}
