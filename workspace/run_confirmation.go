package main

import (
 "crypto/rand"
 "crypto/subtle"
 "encoding/hex"
 "sync"
 "time"
)

// Only the latest review is valid in this local single-operator pilot.
// This is replay protection, not user authentication.
type runConfirmation struct {
 mu sync.Mutex
 token string
 id int64
 file,revision string
 expires time.Time
}
func (c *runConfirmation) issue(id int64,file,revision string,now time.Time)(string,error){
 var raw [32]byte
 if _,err:=rand.Read(raw[:]);err!=nil{return "",err}
 token:=hex.EncodeToString(raw[:])
 c.mu.Lock();defer c.mu.Unlock()
 c.token,c.id,c.file,c.revision,c.expires=token,id,file,revision,now.Add(10*time.Minute)
 return token,nil
}
func (c *runConfirmation) consume(token string,id int64,file,revision string,now time.Time)bool{
 c.mu.Lock();defer c.mu.Unlock()
 if c.token==""||!now.Before(c.expires)||c.id!=id||c.file!=file||c.revision!=revision||subtle.ConstantTimeCompare([]byte(c.token),[]byte(token))!=1{return false}
 c.token=""
 return true
}
