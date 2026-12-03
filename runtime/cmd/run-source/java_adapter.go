package main

import (
 "os"
 "path/filepath"
 "slices"
 "time"
)

const java21 = "/usr/lib/jvm/java-21-openjdk-amd64/bin/javac"
const java17 = "/usr/lib/jvm/java-17-openjdk-amd64/bin/javac"

func javaConfig(tool string) string {
 switch tool {
 case java21: return "/etc/java-21-openjdk"
 case java17: return "/etc/java-17-openjdk"
 default: return ""
 }
}
func javaReady(tool string) bool {
 cfg:=javaConfig(tool)
 if cfg=="" || !installed(tool) || !installed(filepath.Join(filepath.Dir(tool),"java")) {return false}
 canonical,err:=filepath.EvalSymlinks(cfg)
 if err!=nil || canonical!=cfg {return false}
 info,err:=os.Stat(filepath.Join(cfg,"security/java.security"))
 return err==nil && info.Mode().IsRegular()
}
func javaTool() string {
 for _,tool:=range []string{java21,java17} {if javaReady(tool) {return tool}}
 return java21
}
func javaGuestArgs(args []string,tool string) ([]string,string) {
 cfg:=javaConfig(tool)
 i:=slices.Index(args,"--remount-ro")
 if cfg=="" || i<0 {return args,""}
 return slices.Insert(args,i,"--ro-bind",cfg,cfg),tool
}
const javaVerifier = `elif sys.argv[7] == 'java':
    import subprocess
    tool = sys.argv[8]
    configs = {'/usr/lib/jvm/java-21-openjdk-amd64/bin/javac':'/etc/java-21-openjdk','/usr/lib/jvm/java-17-openjdk-amd64/bin/javac':'/etc/java-17-openjdk'}
    assert tool in configs
    assert os.statvfs(configs[tool]).f_flag & os.ST_RDONLY
    assert os.path.isfile(configs[tool] + '/security/java.security')
    os.mkdir('/tmp/classes')
    flags = ['-Xms16m','-Xmx96m','-XX:ActiveProcessorCount=1','-XX:+UseSerialGC','-XX:-UsePerfData','-XX:+DisableAttachMechanism','-Djava.awt.headless=true','-Djava.io.tmpdir=/tmp']
    result = subprocess.run([tool]+['-J'+flag for flag in flags]+['-proc:none','-encoding','UTF-8','-classpath','/tmp/classes','-sourcepath','','-d','/tmp/classes','/source/Main.java'], check=False)
    if result.returncode != 0: sys.exit(1)
    java = os.path.join(os.path.dirname(tool),'java')
    os.execv(java,[java]+flags+['-classpath','/tmp/classes','Main'])
`
func javaBudgetKiB() uint64 {return 256*1024}
func javaTimeout() time.Duration {return 22*time.Second}
func javaLimits(args []string) {
 for i,v:=range args {switch v {
 case "--property=MemoryMax=128M": args[i]="--property=MemoryMax=256M"
 case "--property=RuntimeMaxSec=5s": args[i]="--property=RuntimeMaxSec=15s"
 case "8388608": args[i]="33554432"
 }}
}
