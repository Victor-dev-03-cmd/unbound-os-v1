// Package projectbundle defines the bounded trusted project transport.
package projectbundle

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "regexp"
 "slices"
 "strings"
 "unicode/utf8"
)

const MaxFiles = 16
const MaxFile = 64 * 1024
const MaxSource = 256 * 1024
const MaxInput = 8 * 1024
const MaxPayload = 2 * 1024 * 1024
var namePattern=regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}\.py$`)
func ValidName(name string)bool{return namePattern.MatchString(name)}
type File struct {Name string `json:"name"`; Source string `json:"source"`}
type Bundle struct {Entry string `json:"entry"`; Files []File `json:"files"`; Input string `json:"input"`}
func validText(s string,limit int)bool{return len(s)<=limit&&utf8.ValidString(s)&&!strings.ContainsRune(s,0)}
func Validate(b Bundle)error{
 if Adapter(b.Entry)==""||len(b.Files)==0||len(b.Files)>MaxFiles||!validText(b.Input,MaxInput){return errors.New("invalid entry, file count or program input")}
 seen:=map[string]bool{};total:=0
 for _,f:=range b.Files{
  if !ValidProjectName(b.Entry,f.Name)||seen[f.Name]||!validText(f.Source,MaxFile){return errors.New("invalid or duplicate project file")}
  seen[f.Name]=true;total+=len(f.Source)
 }
 if !seen[b.Entry]||total>MaxSource{return errors.New("entry missing or project source limit exceeded")};return nil
}
func Encode(b Bundle)([]byte,error){
 if err:=Validate(b);err!=nil{return nil,err}
 b.Files=slices.Clone(b.Files);slices.SortFunc(b.Files,func(a,b File)int{return strings.Compare(a.Name,b.Name)})
 return json.Marshal(b)
}
func Decode(r io.Reader)(Bundle,error){
 var b Bundle
 raw,err:=io.ReadAll(io.LimitReader(r,MaxPayload+1));if err!=nil||len(raw)>MaxPayload||!utf8.Valid(raw){return b,errors.New("invalid project payload")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err=d.Decode(&b);err!=nil{return b,errors.New("invalid project JSON")}
 var extra any;if d.Decode(&extra)!=io.EOF{return b,errors.New("trailing project data")}
 return b,Validate(b)
}
// Revision covers the selected entry and every included file, not stdin data.
func Revision(b Bundle)(string,error){b.Input="";raw,err:=Encode(b);if err!=nil{return "",err};sum:=sha256.Sum256(raw);return hex.EncodeToString(sum[:]),nil}
