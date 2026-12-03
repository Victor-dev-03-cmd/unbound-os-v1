package main

import (
 "encoding/xml"
 "errors"
 "html"
 "html/template"
 "io"
 "net/http"
 "strconv"
 "strings"
)

const previewPolicy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'; sandbox"

// Reconstruct a restricted static subset, never return raw student HTML.
// XML tokenization is intentionally conservative; not a full HTML5 parser.
func staticPreview(source string) (string,error) {
 if len(source)>sourceLimit {return "",errors.New("source too large")}
 d:=xml.NewDecoder(strings.NewReader(source));d.Strict=false;d.AutoClose=xml.HTMLAutoClose;d.Entity=xml.HTMLEntity
 allowed:=strings.Fields("h1 h2 h3 h4 h5 h6 p div span ul ol li table thead tbody tfoot tr th td strong em b i small pre code blockquote hr br section article header footer main dl dt dd figure figcaption sub sup button")
 tags:=make(map[string]bool,len(allowed));for _,name:=range allowed{tags[name]=true}
 var b strings.Builder
 b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Static preview</title></head><body>")
 skip:=0
 for n:=0;;n++ {
  if n>8192 || b.Len()>512*1024{return "",errors.New("preview limit exceeded")}
  tok,err:=d.Token();if err==io.EOF{break};if err!=nil{return "",errors.New("unsupported or malformed markup")}
  switch v:=tok.(type){
  case xml.StartElement:
   name:=strings.ToLower(v.Name.Local)
   if skip>0{skip++;continue}
   if name=="head"||name=="script"||name=="style"||name=="title"||name=="iframe"||name=="object"||name=="template"||name=="svg"||name=="math"{skip=1;continue}
   if v.Name.Space!=""||!tags[name]{continue}
   b.WriteString("<"+name)
   if name=="button"{b.WriteString(" type=\"button\" disabled")}
   for _,a:=range v.Attr{if a.Name.Space==""&&strings.EqualFold(a.Name.Local,"style")&&len(a.Value)<=2048{b.WriteString(" style=\""+html.EscapeString(a.Value)+"\"");break}}
   b.WriteString(">")
  case xml.EndElement:
   if skip>0{skip--;continue};name:=strings.ToLower(v.Name.Local);if v.Name.Space==""&&tags[name]&&name!="br"&&name!="hr"{b.WriteString("</"+name+">")}
  case xml.CharData:
   if skip==0{b.WriteString(html.EscapeString(string(v)))}
  }
 }
 b.WriteString("</body></html>");return b.String(),nil
}

var previewPage=template.Must(template.New("preview").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>UNBOUND Static Preview</title><style>body{font:16px system-ui,sans-serif;background:#111820;color:#f0f4f8;margin:0}main{max-width:75rem;margin:2rem auto;padding:1rem}a{color:#9de2cc}iframe{box-sizing:border-box;width:100%;height:70vh;background:white;border:1px solid #506171}</style><main><a href="/studio?id={{.ID}}">Back to editor</a><h1>{{.Name}} — Static preview</h1><p>Saved source only. Restricted HTML and inline CSS; buttons are visual only; no scripts, external resources or interactive forms.</p><iframe title="Sandboxed website preview" sandbox="" src="/preview-content?id={{.ID}}"></iframe></main></html>`))

func (p *projects) preview(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","no-referrer")
 w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; frame-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
 if r.URL.Path=="/preview-content"{w.Header().Set("Content-Security-Policy",previewPolicy)}
 if r.Host!=p.host{http.Error(w,"invalid host",403);return}
 if r.Method!="GET"{w.Header().Set("Allow","GET");http.Error(w,"method not allowed",405);return}
 q:=r.URL.Query();id,err:=strconv.ParseInt(q.Get("id"),10,64);if err!=nil||id<=0||len(q)!=1||len(q["id"])!=1||strconv.FormatInt(id,10)!=q.Get("id"){http.Error(w,"invalid project ID",400);return}
 select{case p.slot<-struct{}{}:defer func(){<-p.slot}();default:http.Error(w,"project manager busy",503);return}
 rows,err:=p.store.list();if err!=nil{http.Error(w,"project list unavailable",503);return};name:="";for _,row:=range rows{if row.ID==id{name=row.Name;break}};if name==""{http.NotFound(w,r);return}
 source,revision,err:=readSource(p.sourceRoot,id);if err!=nil{http.Error(w,"source unavailable",503);return};if revision=="new"{http.Error(w,"save source before preview",409);return}
 w.Header().Set("Content-Type","text/html; charset=utf-8")
 if r.URL.Path=="/preview"{_ = previewPage.Execute(w,struct{ID int64;Name string}{id,name});return}
 document,err:=staticPreview(source);if err!=nil{http.Error(w,"unsupported or malformed markup",422);return};_,_=io.WriteString(w,document)
}
