package main

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "html/template"
 "io"
 "log"
 "net"
 "net/http"
 "net/smtp"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "syscall"
 "time"

 "unbound.local/auth"
)

type card struct { Name, Status, Detail string }
type report struct { Time string; Cards []card; Projects bool `json:"Projects,omitempty"` }
type mail struct { From, To, Data string }
const maxResponse = 2 * 1024 * 1024

func address(port int) string { return net.JoinHostPort("127.0.0.1",strconv.Itoa(port)) }
func client() *http.Client {
 return &http.Client{Timeout: 3*time.Second, Transport: &http.Transport{Proxy:nil}, CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
}
func fetch(c *http.Client,port int,path,token string,v any) error {
 req,e:=http.NewRequest("GET","http://"+address(port)+path,nil); if e!=nil{return e}
 if token!="" {req.Header.Set("Authorization","Bearer "+token)}
 r,e:=c.Do(req); if e!=nil{return e}; defer r.Body.Close()
 if r.StatusCode!=200{return fmt.Errorf("HTTP %d",r.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(r.Body,maxResponse+1)); if e!=nil{return e}; if len(b)>maxResponse{return errors.New("response too large")}
 return json.Unmarshal(b,v)
}
func token(path string)(string,error){
 if !filepath.IsAbs(path){return "",errors.New("absolute token path required")}
 f,e:=os.OpenFile(path,os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0); if e!=nil{return "",e}; defer f.Close()
 info,e:=f.Stat(); if e!=nil{return "",e}; st,ok:=info.Sys().(*syscall.Stat_t); if !info.Mode().IsRegular() || info.Mode().Perm()!=0600 || info.Size()!=64 || !ok || st.Uid!=uint32(os.Geteuid()){return "",errors.New("private 64-byte token file required")}
 b,e:=io.ReadAll(io.LimitReader(f,65)); if e!=nil{return "",e}; if len(b)!=64 || strings.Trim(string(b),"0123456789abcdefABCDEF")!=""{return "",errors.New("invalid token")}; return string(b),nil
}
func baseCount(bin,dir string)(int,error){
 if !filepath.IsAbs(bin)||!filepath.IsAbs(dir){return 0,errors.New("absolute Base executable and test directory required")}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second); defer cancel()
 cmd:=exec.CommandContext(ctx,bin,"--data-dir",dir,"list")
 out,e:=cmd.StdoutPipe(); if e!=nil{return 0,e}; if e=cmd.Start();e!=nil{return 0,e}
 b,e:=io.ReadAll(io.LimitReader(out,maxResponse+1)); if e!=nil||len(b)>maxResponse{_ = cmd.Process.Kill(); _ = cmd.Wait();return 0,errors.New("Base output unavailable or too large")}; if e=cmd.Wait();e!=nil{return 0,e}
 var rows []struct{ID int64; Name string}; if e=json.Unmarshal(b,&rows);e!=nil{return 0,e}; if rows==nil{return 0,errors.New("invalid Base response")}; return len(rows),nil
}
func send(port int,body string) error {
 conn,e:=net.DialTimeout("tcp4",address(port),3*time.Second); if e!=nil{return e}; defer conn.Close()
 _=conn.SetDeadline(time.Now().Add(3*time.Second))
 c,e:=smtp.NewClient(conn,"localhost"); if e!=nil{return e}; defer c.Close()
 if e=c.Mail("workspace@local.test");e!=nil{return e}; if e=c.Rcpt("student@local.test");e!=nil{return e}
 w,e:=c.Data(); if e!=nil{return e}; if _,e=io.WriteString(w,body);e!=nil{return e}; if e=w.Close();e!=nil{return e}; return c.Quit()
}
func demo(c *http.Client,smtpPort,mailPort int,t string) error {
 e,err:=auth.NewScoped(); if err!=nil{return err}
 scope:=auth.Scope{Principal:"demo-student",Session:"workspace-startup",Purpose:"registration"}
 id,code,err:=e.Issue(scope); if err!=nil{return err}
 prefix:="Subject: UNBOUND synthetic OTP\r\n\r\nChallenge: "+id+"\r\nCode: "
 if err=send(smtpPort,prefix+code+"\r\n");err!=nil{return err}
 var rows []mail; if err=fetch(c,mailPort,"/api/v1/inbox",t,&rows);err!=nil{return err}
 for _,m:=range rows {
  if m.From!="workspace@local.test"||m.To!="student@local.test"||!strings.HasPrefix(m.Data,prefix){continue}
  value:=strings.TrimSuffix(strings.TrimPrefix(m.Data,prefix),"\r\n")
  if err=e.Verify(scope,id,value);err!=nil{return err}; if !errors.Is(e.Verify(scope,id,value),auth.ErrInvalid){return errors.New("replay accepted")}; return nil
 }
 return errors.New("synthetic message not found")
}
func collect(core,sp,mp int,bin,dir,t string,runDemo bool) report {
 r:=report{Time:time.Now().Format(time.RFC3339)}
 add:=func(n,s,d string){r.Cards=append(r.Cards,card{n,s,d})}
 c:=client(); defer c.CloseIdleConnections()
 var health map[string]string
 if fetch(c,core,"/api/v1/health","",&health)==nil&&health["status"]=="ok"&&health["mode"]=="local" {add("Core","PASS","Local health endpoint responded")}else{add("Core","CHECK","Local health endpoint unavailable")}
 if count,e:=baseCount(bin,dir);e==nil{add("Base","PASS",fmt.Sprintf("%d test project records",count))}else{add("Base","CHECK","Test project list unavailable")}
 var rows []mail
 if fetch(c,mp,"/api/v1/inbox",t,&rows)==nil&&rows!=nil {add("Mail","PASS",fmt.Sprintf("%d captured messages before demo",len(rows)))}else{add("Mail","CHECK","Protected inbox unavailable")}
 if !runDemo{add("Auth","SKIP","Synthetic OTP demo not requested")}else if demo(c,sp,mp,t)==nil{add("Auth","PASS","Scoped OTP sent, retrieved, verified; replay rejected")}else{add("Auth","CHECK","Synthetic OTP workflow failed; check test services and inbox capacity")}
 return r
}
var page=template.Must(template.New("dashboard").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>UNBOUND Workspace</title><style>body{font:16px system-ui,sans-serif;background:#111820;color:#f0f4f8;margin:0}main{max-width:60rem;margin:2rem auto;padding:1.5rem}h1{letter-spacing:.12em}p{color:#b7c4d0}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:1rem}section{border:1px solid #506171;border-radius:8px;padding:1rem}strong{color:#9de2cc}footer{margin-top:2rem;color:#b7c4d0}</style><main><h1>UNBOUND</h1><p>Developer Workspace | Human Potential. Unrestricted.</p><h2>Startup diagnostics</h2><p>Snapshot: {{.Time}}. Restart to refresh. Synthetic test data only.</p><div class="grid">{{range .Cards}}<section><h2>{{.Name}}</h2><strong>{{.Status}}</strong><p>{{.Detail}}</p></section>{{end}}</div>{{if .Projects}}<p><a style="color:#9de2cc" href="/projects">Open Project Manager</a></p>{{end}}<footer>Local-only diagnostic preview. No accounts, real OTP delivery or IDE yet.</footer></main></html>`))
func handler(host string,r report) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
  w.Header().Set("Cache-Control","no-store"); w.Header().Set("X-Content-Type-Options","nosniff"); w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
  if q.Host!=host{http.Error(w,"invalid host",403);return}; if q.Method!="GET"&&q.Method!="HEAD"{w.Header().Set("Allow","GET, HEAD");http.Error(w,"method not allowed",405);return}
  if q.URL.Path=="/api/v1/status"{w.Header().Set("Content-Type","application/json");if q.Method=="GET"{_ = json.NewEncoder(w).Encode(r)};return}
  if q.URL.Path!="/"{http.NotFound(w,q);return}; w.Header().Set("Content-Type","text/html; charset=utf-8");if q.Method=="HEAD"{return};var b bytes.Buffer;if page.Execute(&b,r)!=nil{http.Error(w,"render failed",500);return};_,_=w.Write(b.Bytes())
 })
}
func main(){
 port:=flag.Int("port",7074,"workspace loopback port"); core:=flag.Int("core-port",7071,"Core loopback port"); sp:=flag.Int("smtp-port",2526,"test SMTP port"); mp:=flag.Int("mail-port",7073,"protected test inbox port"); bin:=flag.String("base-bin","","absolute Base executable path"); dir:=flag.String("base-dir","","absolute disposable Base directory"); tf:=flag.String("mail-token-file","","absolute private token path"); runDemo:=flag.Bool("demo-otp",false,"send one synthetic OTP at startup to disposable inbox")
 runtimeCheckBin:=flag.String("runtime-check-bin","","absolute trusted run-source executable for fixed runtime diagnostic (opt-in)")
 trustedRun:=flag.Bool("enable-trusted-run",false,"enable local owner-only trusted saved-file execution (not for students or shared systems)")
 enableProjects:=flag.Bool("enable-projects",false,"enable synthetic project creation in the specified disposable Base directory")
 flag.Parse(); seen:=map[int]bool{};for _,p:=range []int{*port,*core,*sp,*mp}{if p<1||p>65535||seen[p]{log.Fatal("use distinct valid ports")};seen[p]=true};if flag.NArg()!=0{log.Fatal("unexpected arguments")}
 runner:="";writeTimeout:=10*time.Second
 if *runtimeCheckBin!="" {if !*enableProjects{log.Fatal("runtime diagnostic requires --enable-projects")};var err error;runner,err=runtimeCheckBinary(*runtimeCheckBin);if err!=nil{log.Fatal(err)};writeTimeout=80*time.Second}
 if *trustedRun && runner==""{log.Fatal("trusted run requires --runtime-check-bin and --enable-projects")}
 t,e:=token(*tf);if e!=nil{log.Fatal("token file unavailable or invalid")}; if !filepath.IsAbs(*bin)||!filepath.IsAbs(*dir){log.Fatal("absolute Base executable and disposable directory required")}
 l,e:=net.Listen("tcp4",address(*port));if e!=nil{log.Fatal(e)};defer l.Close()
 r:=collect(*core,*sp,*mp,*bin,*dir,t,*runDemo);r.Projects=*enableProjects;for _,v:=range r.Cards{log.Printf("%s: %s — %s",v.Name,v.Status,v.Detail)}
 var h http.Handler=handler(address(*port),r)
 if *enableProjects { pm,err:=newProjects(address(*port),cliProjects{*bin,*dir});if err!=nil{log.Fatal(err)};pm.sourceRoot=filepath.Join(*dir,"studio");if runner!=""{pm.runtimeCheck=newRuntimeDiagnostic(pm.host,pm.csrf,runner);if *trustedRun{pm.trustedRun=&trustedProjectRunner{host:pm.host,csrf:pm.csrf,slot:pm.runtimeCheck.slot,load:pm.loadTrustedSnapshot,run:func(id,source string)runtimeCheckResult{return runRuntimeSource(runner,id,source)}};pm.projectRun=newPythonProjectRunner(pm,runner)}};h=projectRoutes(h,pm) }
 log.Printf("UNBOUND Workspace: http://%s",address(*port));s:=&http.Server{Handler:h,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:writeTimeout,IdleTimeout:5*time.Second,MaxHeaderBytes:8192};log.Fatal(s.Serve(l))
}
