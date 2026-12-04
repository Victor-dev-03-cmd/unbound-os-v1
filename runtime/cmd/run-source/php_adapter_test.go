package main

import (
 "slices"
 "strings"
 "testing"
)

func TestPHPAdapter(t *testing.T) {
 if !slices.Contains([]string{"/usr/bin/php8.3","/usr/bin/php8.4","/usr/bin/php8.2","/usr/bin/php8.5"},phpTool()) {t.Fatal("unsupported CLI path")}
 for _,v:=range []string{"'-n'","'memory_limit=32M'","'display_errors=stderr'","'log_errors=0'","'html_errors=0'","'-f','/source/main.php'","os.execv(tool"} {if !strings.Contains(phpVerifier,v){t.Fatal(v)}}
}
