package main

import "time"

// Both candidates are inside the existing read-only /usr mount. Never mount
// an operator's home or download an alternative toolchain.
func goTool() string {
 if installed("/usr/local/go/bin/go") {return "/usr/local/go/bin/go"}
 return "/usr/bin/go"
}

const goVerifier = `elif sys.argv[7] == 'go':
    import subprocess
    tool = sys.argv[8]
    assert tool in ('/usr/local/go/bin/go','/usr/bin/go')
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
