package main

import (
	"errors"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type memoryProjects struct {
	rows []project
	fail bool
}

func (m *memoryProjects) list() ([]project, error) { return m.rows, nil }
func (m *memoryProjects) add(n string) error {
	if m.fail {
		return errors.New("storage failure")
	}
	m.rows = append(m.rows, project{int64(len(m.rows) + 1), n})
	return nil
}
func projectRequest(p *projects, method, host, origin, csrf, name string) *httptest.ResponseRecorder {
	form := url.Values{"csrf": {csrf}, "name": {name}}
	r := httptest.NewRequest(method, "http://"+host+"/projects", strings.NewReader(form.Encode()))
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, r)
	return w
}
func TestProjectCreate(t *testing.T) {
	m := &memoryProjects{}
	p, e := newProjects("127.0.0.1:7074", m)
	if e != nil {
		t.Fatal(e)
	}
	host := p.host
	origin := "http://" + host
	if w := projectRequest(p, "POST", host, origin, p.csrf, "தமிழ் <script>"); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	w := projectRequest(p, "GET", host, "", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "தமிழ் &lt;script&gt;") || strings.Contains(w.Body.String(), "<script>") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := projectRequest(p, "POST", host, origin, p.csrf, "தமிழ் <script>"); w.Code != 409 {
		t.Fatal(w.Code)
	}
}
func TestProjectProtection(t *testing.T) {
	m := &memoryProjects{}
	p, e := newProjects("127.0.0.1:7074", m)
	if e != nil {
		t.Fatal(e)
	}
	host := p.host
	origin := "http://" + host
	for _, v := range []struct {
		method, host, origin, csrf, name string
		status                           int
	}{{"POST", host, "http://evil.test", p.csrf, "ok", 403}, {"POST", host, "", p.csrf, "ok", 403}, {"POST", host, origin, "wrong", "ok", 403}, {"POST", "evil.test", origin, p.csrf, "ok", 403}, {"POST", host, origin, p.csrf, " bad", 400}, {"POST", host, origin, p.csrf, strings.Repeat("x", 5000), 400}, {"DELETE", host, origin, p.csrf, "ok", 405}} {
		w := projectRequest(p, v.method, v.host, v.origin, v.csrf, v.name)
		if w.Code != v.status || len(m.rows) != 0 {
			t.Fatal(v.status, w.Code)
		}
	}
}
func TestProjectLimitAndFailure(t *testing.T) {
	m := &memoryProjects{fail: true}
	p, e := newProjects("127.0.0.1:7074", m)
	if e != nil {
		t.Fatal(e)
	}
	host := p.host
	origin := "http://" + host
	if w := projectRequest(p, "POST", host, origin, p.csrf, "ok"); w.Code != 503 || len(m.rows) != 0 {
		t.Fatal(w.Code)
	}
	m.rows = make([]project, projectLimit)
	if w := projectRequest(p, "POST", host, origin, p.csrf, "ok"); w.Code != 409 {
		t.Fatal(w.Code)
	}
}
