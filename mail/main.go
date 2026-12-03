package main

import (
 "bufio"
 "encoding/json"
 "crypto/subtle"
 "flag"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "strings"
 "sync"
 "time"
)

const maxMessage = 64 * 1024
const maxInbox = 16

type message struct {
 From string `json:"from"`
 To string `json:"to"`
 Data string `json:"data"`
}
type inbox struct {
 mu sync.Mutex
 messages []message
 persist func(message) error
 erase func() error
}
func (b *inbox) add(m message) bool {
 b.mu.Lock(); defer b.mu.Unlock()
 if len(b.messages) >= maxInbox { return false }
 if b.persist != nil && b.persist(m) != nil { return false }
 b.messages = append(b.messages,m); return true
}
func (b *inbox) snapshot() []message {
 b.mu.Lock(); defer b.mu.Unlock()
 return append([]message{},b.messages...)
}
func (b *inbox) clear() error {
 b.mu.Lock(); defer b.mu.Unlock()
 if b.erase != nil { if err:=b.erase(); err!=nil { return err } }
 b.messages=nil
 return nil
}
func line(r *bufio.Reader) (string,error) {
 v,e := r.ReadSlice('\n')
 if e != nil { return "",e }
 if len(v)<2 || v[len(v)-2]!='\r' { return "",fmt.Errorf("CRLF required") }
 return string(v[:len(v)-2]),nil
}
func path(s,prefix string) (string,bool) {
 if !strings.HasPrefix(strings.ToUpper(s),prefix) { return "",false }
 v:=s[len(prefix):]
 if len(v)<3 || len(v)>254 || v[0]!='<' || v[len(v)-1]!='>' { return "",false }
 v=v[1:len(v)-1]
 if strings.ContainsAny(v,"<> \t\r\n\x00") || strings.Count(v,"@")!=1 { return "",false }
 return v,true
}
func session(c net.Conn,b *inbox) {
 defer c.Close()
 _=c.SetDeadline(time.Now().Add(30*time.Second))
 r:=bufio.NewReaderSize(c,4096)
 reply:=func(s string) bool { _,e:=io.WriteString(c,s+"\r\n"); return e==nil }
 if !reply("220 unbound.local test capture only") { return }
 greeted:=false
 from,to:="",""
 for n:=0;n<100;n++ {
  s,e:=line(r); if e!=nil { return }
  verb,arg,_:=strings.Cut(s," ")
  switch strings.ToUpper(verb) {
  case "HELO","EHLO":
   if arg=="" { if !reply("501 hostname required") { return }; continue }
   greeted=true; from,to="",""; if !reply("250 unbound.local") { return }
  case "MAIL":
   if !greeted { if !reply("503 greet first") { return }; continue }
   from,to="",""
   v,ok:=path(arg,"FROM:"); if !ok { if !reply("501 use FROM:<address>") { return }; continue }
   from=v; if !reply("250 OK") { return }
  case "RCPT":
   if from=="" || to!="" { if !reply("503 one recipient per message") { return }; continue }
   v,ok:=path(arg,"TO:"); if !ok || !strings.HasSuffix(strings.ToLower(v),".test") { if !reply("550 only .test recipients accepted") { return }; continue }
   to=v; if !reply("250 OK") { return }
  case "DATA":
   if from=="" || to=="" || arg!="" { if !reply("503 envelope required") { return }; continue }
   if !reply("354 end with dot line") { return }
   var data strings.Builder
   for {
    v,e:=line(r); if e!=nil { return }
    if v=="." { break }
    if strings.HasPrefix(v,"..") { v=v[1:] }
    if data.Len()+len(v)+2>maxMessage { reply("552 message too large"); return }
    data.WriteString(v); data.WriteString("\r\n")
   }
   ok:=b.add(message{from,to,data.String()}); from,to="",""
   if !ok { if !reply("452 inbox full or storage unavailable") { return } } else if !reply("250 captured locally") { return }
  case "RSET": from,to="",""; if !reply("250 OK") { return }
  case "NOOP": if !reply("250 OK") { return }
  case "QUIT": reply("221 bye"); return
  default: if !reply("502 unsupported") { return }
  }
 }
}
func api(b *inbox,host,token string) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Content-Security-Policy","default-src 'none'; frame-ancestors 'none'")
  if r.Host!=host { http.Error(w,"invalid host",403); return }
  if token=="" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+token))!=1 { w.Header().Set("WWW-Authenticate","Bearer"); http.Error(w,"authorization required",401); return }
  if r.URL.Path!="/api/v1/inbox" { http.NotFound(w,r); return }
  if r.Method=="DELETE" {
   if r.Header.Get("X-Unbound-Confirm")!="clear-all" { http.Error(w,"explicit confirmation required",400); return }
   if err:=b.clear(); err!=nil { http.Error(w,"storage unavailable",503); return }
   w.WriteHeader(http.StatusNoContent); return
  }
  if r.Method!="GET" { w.Header().Set("Allow","GET, DELETE"); http.Error(w,"method not allowed",405); return }
  w.Header().Set("Content-Type","application/json")
  _=json.NewEncoder(w).Encode(b.snapshot())
 })
}
func main() {
 smtp:=flag.Int("smtp-port",2525,"loopback SMTP port")
 web:=flag.Int("http-port",7072,"loopback inbox port")
 dataDir:=flag.String("data-dir","","absolute private directory for persistent SQLite inbox (empty = volatile)")
 tokenFile:=flag.String("token-file","","absolute path to a private 64-hex-character inbox token file (required)")
 flag.Parse()
 if flag.NArg()!=0 || *smtp<1 || *smtp>65535 || *web<1 || *web>65535 || *smtp==*web { log.Fatal("choose distinct valid ports") }
 token,e:=loadToken(*tokenFile); if e!=nil { log.Fatal(e) }
 addr:=func(p int) string { return fmt.Sprintf("127.0.0.1:%d",p) }
 l,e:=net.Listen("tcp4",addr(*smtp)); if e!=nil { log.Fatal(e) }; defer l.Close()
 h,e:=net.Listen("tcp4",addr(*web)); if e!=nil { log.Fatal(e) }; defer h.Close()
 b:=&inbox{}
 mode:="volatile"
 if *dataDir!="" { var closeStore func(); b,closeStore,e=openPersistent(*dataDir); if e!=nil { log.Fatal(e) }; defer closeStore(); mode="persistent" }
 srv:=&http.Server{Handler:api(b,addr(*web),token),ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:5*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:8192}
 go func(){ log.Fatal(srv.Serve(h)) }()
 log.Printf("UNBOUND Mail: SMTP %s; inbox http://%s/api/v1/inbox; %s test messages only",addr(*smtp),addr(*web),mode)
 slots:=make(chan struct{},4)
 for { c,e:=l.Accept(); if e!=nil { log.Fatal(e) }; select { case slots<-struct{}{}: go func(){ defer func(){<-slots}(); session(c,b) }(); default: c.Close() } }
}
