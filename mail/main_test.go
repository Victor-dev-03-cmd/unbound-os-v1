package main

import (
 "bufio"
 "encoding/json"
 "fmt"
 "net"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestCapture(t *testing.T) {
 b:=&inbox{}; a,c:=net.Pipe(); defer a.Close(); _=a.SetDeadline(time.Now().Add(2*time.Second)); go session(c,b)
 r:=bufio.NewReader(a)
 read:=func(code string){t.Helper(); s,e:=r.ReadString('\n'); if e!=nil || !strings.HasPrefix(s,code) {t.Fatalf("%q %v; want %s",s,e,code)}}
 send:=func(s,code string){t.Helper(); if _,e:=fmt.Fprint(a,s+"\r\n"); e!=nil {t.Fatal(e)}; read(code)}
 read("220"); send("DATA","503"); send("EHLO local","250"); send("MAIL FROM:<dev@local.test>","250"); send("RCPT TO:<x@example.com>","550"); send("RCPT TO:<student@local.test>","250"); send("DATA","354"); send("Subject: Test\r\n\r\nHello\r\n..dot\r\n.","250"); send("QUIT","221")
 rows:=b.snapshot(); if len(rows)!=1 || !strings.Contains(rows[0].Data,"\r\n.dot\r\n") {t.Fatalf("%+v",rows)}
}
func TestLimits(t *testing.T) {
 b:=&inbox{}; for n:=0;n<maxInbox;n++ {if !b.add(message{}) {t.Fatal("early limit")}}; if b.add(message{}) {t.Fatal("inbox overflow")}
 if _,e:=line(bufio.NewReaderSize(strings.NewReader(strings.Repeat("x",5000)+"\r\n"),4096)); e==nil {t.Fatal("accepted long line")}
}
func TestAPI(t *testing.T) {
 b:=&inbox{}; b.add(message{Data:"<script>alert(1)</script>"}); h:=api(b,"127.0.0.1:7072","test-token")
 for _,v:=range []struct{method,host,path string; code int}{{"GET","127.0.0.1:7072","/api/v1/inbox",200},{"GET","evil.test","/api/v1/inbox",403},{"POST","127.0.0.1:7072","/api/v1/inbox",405},{"GET","127.0.0.1:7072","/",404}} {w:=httptest.NewRecorder(); r:=httptest.NewRequest(v.method,"http://"+v.host+v.path,nil); r.Header.Set("Authorization","Bearer test-token"); h.ServeHTTP(w,r); if w.Code!=v.code {t.Fatal(w.Code,v.code)}; if v.code==200 {var m []message; if json.Unmarshal(w.Body.Bytes(),&m)!=nil || len(m)!=1 || w.Header().Get("Content-Type")!="application/json" || strings.Contains(w.Body.String(),"<script>") {t.Fatal(w.Body.String())}}}
}
