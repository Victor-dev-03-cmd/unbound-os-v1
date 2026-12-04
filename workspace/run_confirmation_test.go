package main

import (
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestRunConfirmation(t *testing.T){
 var c runConfirmation
 now:=time.Now()
 issue:=func()string{t.Helper();v,e:=c.issue(1,"main.py","rev",now);if e!=nil||len(v)!=64{t.Fatal(e)};return v}
 first:=issue();second:=issue()
 if first==second||c.consume(first,1,"main.py","rev",now){t.Fatal("old review accepted")}
 for _,v:=range []struct{id int64;file,rev string}{{2,"main.py","rev"},{1,"other.py","rev"},{1,"main.py","changed"}}{if c.consume(second,v.id,v.file,v.rev,now){t.Fatal("wrong scope accepted")}}
 if !c.consume(second,1,"main.py","rev",now)||c.consume(second,1,"main.py","rev",now){t.Fatal("single use failed")}
 expired:=issue();if c.consume(expired,1,"main.py","rev",now.Add(10*time.Minute)){t.Fatal("expired accepted")}
 token:=issue();var wg sync.WaitGroup;var accepted atomic.Int32
 for i:=0;i<16;i++{wg.Add(1);go func(){defer wg.Done();if c.consume(token,1,"main.py","rev",now){accepted.Add(1)}}()};wg.Wait()
 if accepted.Load()!=1{t.Fatal(accepted.Load())}
}
