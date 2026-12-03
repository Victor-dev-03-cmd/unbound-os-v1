package main

import (
 "os"
 "path/filepath"
 "regexp"
 "slices"
 "time"
)

const brewGoBin = "/home/linuxbrew/.linuxbrew/bin/go"
const guestGoRoot = "/opt/unbound-go"
var brewGoPath = regexp.MustCompile(`^/home/linuxbrew/\.linuxbrew/Cellar/go/[0-9]+\.[0-9]+\.[0-9]+(_[0-9]+)?/libexec/bin/go$`)

// Accept only the canonical versioned Go installation, not an arbitrary PATH.
func brewGoRoot(tool string) string {
 if !brewGoPath.MatchString(tool) {return ""}
 return filepath.Dir(filepath.Dir(tool))
}
func usableBrewGo(tool string) bool {
 root:=brewGoRoot(tool)
 if root=="" || !installed(tool) {return false}
 canonical,err:=filepath.EvalSymlinks(root)
 if err!=nil || canonical!=root {return false}
 info,err:=os.Stat(filepath.Join(root,"src"))
 return err==nil && info.IsDir() && installed(filepath.Join(root,"pkg/tool/linux_amd64/compile")) && installed(filepath.Join(root,"pkg/tool/linux_amd64/link"))
}

// Conventional /usr installations take precedence. Linuxbrew is a trusted
// operator-installed toolchain; never expose the full prefix or home directory.
func goTool() string {
 if installed("/usr/local/go/bin/go") {return "/usr/local/go/bin/go"}
 if installed("/usr/bin/go") {return "/usr/bin/go"}
 if tool,err:=filepath.EvalSymlinks(brewGoBin);err==nil && usableBrewGo(tool) {return tool}
 return "/usr/bin/go"
}

// Insert the single read-only mount before the sandbox root becomes read-only.
// An invalid selection leaves the guest verifier with an invalid tool (fail closed).
func goGuestArgs(args []string, tool string) ([]string,string) {
 if tool=="/usr/local/go/bin/go" || tool=="/usr/bin/go" {return args,tool}
 root:=brewGoRoot(tool)
 i:=slices.Index(args,"--remount-ro")
 if root=="" || i<0 {return args,""}
 return slices.Insert(args,i,"--ro-bind",root,guestGoRoot),guestGoRoot+"/bin/go"
}

const goVerifier = `elif sys.argv[7] == 'go':
    import subprocess
    tool = sys.argv[8]
    assert tool in ('/usr/local/go/bin/go','/usr/bin/go','/opt/unbound-go/bin/go')
    if tool == '/opt/unbound-go/bin/go':
        assert os.statvfs('/opt/unbound-go').f_flag & os.ST_RDONLY
        assert not os.path.exists('/home/linuxbrew')
        os.environ['GOROOT'] = '/opt/unbound-go'
    os.mkdir('/tmp/gocache')
    os.mkdir('/tmp/gowork')
    os.environ.update(GOENV='off', GOTOOLCHAIN='local', GOPROXY='off', GOSUMDB='off', GO111MODULE='off', CGO_ENABLED='0', GOMAXPROCS='1', GOCACHE='/tmp/gocache', GOTMPDIR='/tmp/gowork', GOPATH='/tmp/gopath', GOTELEMETRY='off')
    result = subprocess.run([tool,'build','-p=1','-trimpath','-buildvcs=false','-ldflags=-s -w','-o','/tmp/program','/source/main.go'], check=False)
    if result.returncode != 0: sys.exit(1)
    os.execv('/tmp/program', ['program'])
`

func goBudgetKiB() uint64 { return 512*1024 }
func goTimeout() time.Duration { return 52*time.Second }
func goLimits(args []string) {
 for i,v:=range args {switch v {
 case "--property=MemoryMax=128M": args[i]="--property=MemoryMax=512M"
 case "--property=RuntimeMaxSec=5s": args[i]="--property=RuntimeMaxSec=45s"
 case "--property=LimitFSIZE=8M": args[i]="--property=LimitFSIZE=32M"
 case "8388608": args[i]="134217728"
 }}
}
