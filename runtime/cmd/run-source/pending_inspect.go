package main

import (
 "errors"
 "fmt"
 "os"
 "strings"
)

const pendingRecordSize=len("unbound-source-0123456789abcdef0123456789abcdef.service\n")

type pendingReport struct {
 Status string `json:"status"`
 Unit string `json:"unit,omitempty"`
 LoadState string `json:"load_state,omitempty"`
 ActiveState string `json:"active_state,omitempty"`
 ServiceInactive bool `json:"service_inactive"`
 Detail string `json:"detail"`
}

func (j *jobLease) pendingUnit() (string,error) {
 info,err:=j.file.Stat();if err!=nil{return "",err}
 if info.Size()==0{return "",nil}
 if info.Size()!=int64(pendingRecordSize){return "",errors.New("malformed pending record")}
 b:=make([]byte,pendingRecordSize)
 if _,err=j.file.ReadAt(b,0);err!=nil{return "",err}
 unit,ok:=strings.CutSuffix(string(b),"\n")
 if !ok || !jobUnitPattern.MatchString(unit){return "",errors.New("malformed pending record")}
 return unit,nil
}

// A snapshot never authorizes record deletion or a new job.
func inspectPending(dir string,uid uint32,query func(...string)(string,error)) pendingReport {
 lease,err:=openLockedJob(dir,uid,true)
 if errors.Is(err,errNoJobRecord){return pendingReport{Status:"CLEAR",Detail:"no pending record at inspection time"}}
 if err!=nil{return pendingReport{Status:"BLOCKED",Detail:err.Error()}}
 defer lease.close()
 unit,err:=lease.pendingUnit()
 if err!=nil{return pendingReport{Status:"BLOCKED",Detail:"pending record unreadable or malformed; retained"}}
 if unit==""{return pendingReport{Status:"CLEAR",Detail:"no pending record at inspection time"}}
 r:=pendingReport{Status:"PENDING",Unit:unit,Detail:"record retained; snapshot does not authorize recovery"}
 state,err:=query("show","--property=LoadState","--property=ActiveState","--property=MainPID","--property=ControlPID",unit)
 if err!=nil {r.Detail="systemd state unavailable; record retained";return r}
 fields:=map[string]string{}
 for _,line:=range strings.Split(state,"\n") {k,v,ok:=strings.Cut(line,"=");if ok{fields[k]=v}}
 r.LoadState=fields["LoadState"];r.ActiveState=fields["ActiveState"]
 r.ServiceInactive=inactive(state)
 return r
}
func inspectLocalPending() pendingReport {
 if os.Geteuid()==0{return pendingReport{Status:"BLOCKED",Detail:"run as normal desktop user, never root"}}
 return inspectPending(fmt.Sprintf("/run/user/%d",os.Geteuid()),uint32(os.Geteuid()),control)
}
