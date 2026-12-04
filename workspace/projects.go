package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"mime"
	"net/http"
	"os/exec"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const projectLimit = 128

type project struct {
	ID   int64
	Name string
}
type projectStore interface {
	list() ([]project, error)
	add(string) error
}
type cliProjects struct{ bin, dir string }

func (s cliProjects) run(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.bin, append([]string{"--data-dir", s.dir}, args...)...)
	out, e := cmd.StdoutPipe()
	if e != nil {
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	b, e := io.ReadAll(io.LimitReader(out, maxResponse+1))
	if e != nil || len(b) > maxResponse {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, errors.New("Base output unavailable")
	}
	if e = cmd.Wait(); e != nil {
		return nil, e
	}
	return b, nil
}
func (s cliProjects) list() ([]project, error) {
	b, e := s.run("list")
	if e != nil {
		return nil, e
	}
	var rows []project
	if e = json.Unmarshal(b, &rows); e != nil || rows == nil || len(rows) > projectLimit {
		return nil, errors.New("invalid or oversized project list")
	}
	return rows, nil
}
func (s cliProjects) add(name string) error { _, e := s.run("add", name); return e }
func validProject(name string) bool {
	return utf8.ValidString(name) && strings.TrimSpace(name) == name && utf8.RuneCountInString(name) >= 1 && utf8.RuneCountInString(name) <= 100 && strings.IndexFunc(name, unicode.IsControl) < 0
}

type projects struct {
	host, csrf string
 sourceRoot string
 runtimeCheck *runtimeDiagnostic
 trustedRun *trustedProjectRunner
 projectRun *pythonProjectRunner
	store      projectStore
	slot       chan struct{}
}

func newProjects(host string, store projectStore) (*projects, error) {
	var raw [32]byte
	if _, e := rand.Read(raw[:]); e != nil {
		return nil, e
	}
	return &projects{host:host, csrf:hex.EncodeToString(raw[:]), store:store, slot:make(chan struct{}, 1)}, nil
}

var projectPage = template.Must(template.New("projects").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>UNBOUND Projects</title><style>body{font:16px system-ui,sans-serif;background:#111820;color:#f0f4f8;margin:0}main{max-width:55rem;margin:2rem auto;padding:1.5rem}a{color:#9de2cc}section{border:1px solid #506171;border-radius:8px;padding:1rem;margin:1rem 0}input,button{font:inherit;padding:.6rem;margin:.4rem 0;max-width:100%}input{box-sizing:border-box;width:100%}button{cursor:pointer}li{padding:.4rem;overflow-wrap:anywhere}</style><main><p><a href="/">UNBOUND Workspace</a></p><h1>Project Manager</h1><p>Local synthetic test projects. Project records and optional source editor. Execution is disabled unless explicitly enabled for trusted local use.</p><section><h2>Create project</h2><form method="post" action="/projects"><input type="hidden" name="csrf" value="{{.CSRF}}"><label for="name">Project name</label><input id="name" name="name" maxlength="100" required><button type="submit">Create project</button></form></section><section><h2>Saved projects ({{len .Rows}} / 128)</h2><ul>{{range .Rows}}<li>{{.Name}} {{if $.Studio}}<a href="/studio?id={{.ID}}">Open editor</a>{{end}}</li>{{else}}<li>No projects yet.</li>{{end}}</ul></section></main></html>`))

func projectRoutes(fallback http.Handler, p *projects) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/trusted-project" && p.projectRun != nil { p.projectRun.ServeHTTP(w,r); return }
		if r.URL.Path == "/trusted-run" && p.trustedRun != nil { p.trustedRun.ServeHTTP(w,r); return }
		if r.URL.Path == "/runtime-check" && p.runtimeCheck != nil { p.runtimeCheck.ServeHTTP(w,r); return }
		if r.URL.Path == "/kits" { p.kits(w,r); return }
		if r.URL.Path == "/languages" { p.languages(w,r); return }
		if r.URL.Path == "/files" && p.sourceRoot != "" { p.files(w,r); return }
		if r.URL.Path == "/studio" && p.sourceRoot != "" { p.studio(w,r); return }
		if (r.URL.Path == "/preview" || r.URL.Path == "/preview-content") && p.sourceRoot != "" { p.preview(w,r); return }
		if r.URL.Path != "/projects" {
			fallback.ServeHTTP(w, r)
			return
		}
		p.ServeHTTP(w, r)
	})
}
func (p *projects) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	w.Header().Set("Referrer-Policy", "same-origin")
	if r.Host != p.host {
		http.Error(w, "invalid host", 403)
		return
	}
	if r.Method != "GET" && r.Method != "POST" {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", 405)
		return
	}
	var name string
	if r.Method == "POST" {
		if r.Header.Get("Origin") != "http://"+p.host {
			http.Error(w, "invalid origin", 403)
			return
		}
		kind, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if e != nil || kind != "application/x-www-form-urlencoded" {
			http.Error(w, "invalid form", 415)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if r.ParseForm() != nil || len(r.PostForm) != 2 || len(r.PostForm["csrf"]) != 1 || len(r.PostForm["name"]) != 1 {
			http.Error(w, "invalid form", 400)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")), []byte(p.csrf)) != 1 {
			http.Error(w, "invalid form token", 403)
			return
		}
		name = r.PostForm.Get("name")
		if !validProject(name) {
			http.Error(w, "invalid project name", 400)
			return
		}
	}
	select {
	case p.slot <- struct{}{}:
		defer func() { <-p.slot }()
	default:
		http.Error(w, "project manager busy", 503)
		return
	}
	rows, e := p.store.list()
	if e != nil {
		http.Error(w, "project list unavailable", 503)
		return
	}
	if r.Method == "POST" {
		if len(rows) >= projectLimit {
			http.Error(w, "project limit reached", 409)
			return
		}
		for _, row := range rows {
			if row.Name == name {
				http.Error(w, "project already exists", 409)
				return
			}
		}
		if e = p.store.add(name); e != nil {
			http.Error(w, "project could not be saved", 503)
			return
		}
		http.Redirect(w, r, "/projects", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = projectPage.Execute(w, struct {
		CSRF string
		Rows []project
 Studio bool
	}{p.csrf, rows, p.sourceRoot!=""})
}

func (p *projects) loadTrustedSnapshot(id int64,file string)(trustedSnapshot,int){
 select{case p.slot<-struct{}{}:defer func(){<-p.slot}();default:return trustedSnapshot{},503}
 rows,err:=p.store.list();if err!=nil{return trustedSnapshot{},503}
 for _,row:=range rows{if row.ID==id{
  body,revision,err:=readNamed(p.sourceRoot,id,file);if err!=nil{return trustedSnapshot{},503}
  return trustedSnapshot{row.Name,body,revision},200
 }}
 return trustedSnapshot{},404
}
