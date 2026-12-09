#!/usr/bin/env python3
"""Sequential acceptance of fixed, trusted language fixtures; not a sandbox audit."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from memory_retry import with_headroom_retry


@dataclass(frozen=True)
class Case:
    language: str
    positive: str
    negative: str
    diagnostic: str
    label: str = ""


CASES = (
    Case('python', 'print(sum(range(1, 11)))', 'print(', 'SyntaxError'),
    Case('quickjs', 'console.log(Array.from({length:10}, (_,i)=>i+1).reduce((a,b)=>a+b,0));', 'let broken = ;', 'SyntaxError'),
    Case('tcc', '#include <stdio.h>\nint main(void){int s=0;for(int i=1;i<=10;i++)s+=i;printf("%d\\n",s);return 0;}', 'int main(void){return missing;}', 'missing'),
    Case('cpp', '#include <iostream>\nint main(){int s=0;for(int i=1;i<=10;i++)s+=i;std::cout<<s<<"\\n";}', 'int main(){return ;}', 'return'),
    Case('typescript', 'const values: number[] = [10,20,25]; console.log(values.reduce((a,b)=>a+b,0));', 'const broken: number = ;', 'Unexpected'),
    Case('sql', 'CREATE TABLE scores(value INTEGER); INSERT INTO scores VALUES (10),(20),(25); SELECT SUM(value) FROM scores;', 'SELECT SUM(value) FROM scores;', 'no such table'),
    Case('rust', 'fn main(){let sum:i32=(1..=10).sum();println!("{}",sum);}', 'fn main(){let n:i32="bad";}', 'E0308'),
    Case('go', 'package main\nimport "fmt"\nfunc main(){s:=0;for i:=1;i<=10;i++{s+=i};fmt.Println(s)}', 'package main\nfunc main(){var n int="bad"; _=n}', 'cannot use'),
    Case('java', 'public class Main {public static void main(String[] args){int s=0;for(int i=1;i<=10;i++)s+=i;System.out.println(s);}}', 'public class Main {public static void main(String[] args){int n="bad";}}', 'incompatible types'),
    Case('php', '<?php echo array_sum(range(1,10)), "\\n";', '<?php $broken = ;', 'Parse error'),
)


def project_payload(helper, program_input):
    return json.dumps({"entry": "main.py", "files": [
        {"name": "main.py", "source": "from helper import x\nprint(x + int(input()))\n"},
        {"name": "helper.py", "source": helper},
    ], "input": program_input})


PROJECT_CASES = (
    Case('python-project', project_payload('x=48\n', '7\n'), project_payload('x=\n', '7\n'), 'SyntaxError', 'project-import'),
    Case('python-project', project_payload('x=50\n', '5\n'), project_payload('x=50\n', ''), 'EOFError', 'project-input'),
)


def compiled_payload(ext, broken=False):
    return json.dumps({"entry":"main."+ext,"files":[
        {"name":"main."+ext,"source":'#include <stdio.h>\n#include "helper.h"\nint main(void){int n;if(scanf("%d",&n)!=1)return 1;printf("%d\\n",value()+n);return 0;}\n'},
        {"name":"helper."+ext,"source":'int value(void){return missing;}\n' if broken else '#include "helper.h"\nint value(void){return 48;}\n'},
        {"name":"helper.h","source":"int value(void);\n"},
    ],"input":"7\n"})


COMPILED_CASES = (
    Case('c-project', compiled_payload('c'), compiled_payload('c', True), 'missing'),
    Case('cpp-project', compiled_payload('cpp'), compiled_payload('cpp', True), 'missing'),
)


def verdict(completed, diagnostic=None):
    try:
        report = json.loads(completed.stdout)
    except (ValueError, TypeError):
        return 'FAIL', 'runner did not return valid JSON'
    if not isinstance(report, dict) or any(not isinstance(report.get(k), str) for k in ('status', 'stdout', 'stderr')) or type(report.get('service_inactive')) is not bool:
        return 'FAIL', 'invalid runner report schema'
    status = report['status']
    if status == 'BLOCKED' and completed.returncode == 1:
        return 'BLOCKED', str(report.get('detail', 'preflight blocked'))[:300]
    if not report['service_inactive']:
        return 'FAIL', 'service inactive state not confirmed'
    if diagnostic is None:
        ok = completed.returncode == 0 and status == 'PASS' and report['stdout'] == '55\n' and report['stderr'] == ''
    else:
        ok = completed.returncode == 1 and status == 'ERROR' and report['stdout'] == '' and diagnostic.lower() in report['stderr'].lower()
    if ok:
        return 'PASS', ''
    return 'FAIL', f"unexpected result: rc={completed.returncode}, status={status}, stdout={report['stdout'][:80]!r}, stderr={report['stderr'][:300]!r}"


def run_suite(binary, cases=CASES):
    counts = {'PASS': 0, 'FAIL': 0, 'BLOCKED': 0}
    for case in cases:
        for kind, source, marker in (('positive', case.positive, None), ('negative', case.negative, case.diagnostic)):
            try:
                result = with_headroom_retry(
                    lambda: subprocess.run([str(binary), '--trusted', case.language], input=source+'\n', text=True, encoding='utf-8', errors='replace', capture_output=True, timeout=90),
                    lambda attempt, maximum, delay: print(
                        f'{case.label or case.language:15} {kind:8} WAIT: insufficient available host memory; retry {attempt}/{maximum} in {delay}s', flush=True))
            except (OSError, subprocess.TimeoutExpired) as exc:
                print(f'{case.label or case.language:15} {kind:8} FAIL: runner invocation interrupted ({type(exc).__name__}); stopping suite', flush=True)
                return 1
            status, detail = verdict(result, marker)
            counts[status] += 1
            print(f'{case.label or case.language:15} {kind:8} {status}' + (f': {detail}' if detail else ''), flush=True)
            # A malformed report or failed cleanup must not be followed by another job.
            if status == 'FAIL':
                print('Stopped on unexpected result; inspect before retrying.', flush=True)
                return 1
            if status == 'BLOCKED':
                print('Stopped on blocked preflight; inspect before retrying.', flush=True)
                return 1
    print(f"Acceptance: {counts['PASS']}/{2*len(cases)} PASS", flush=True)
    return 0


def main():
    if os.geteuid() == 0:
        print('Run as a normal desktop user, not root.', file=sys.stderr)
        return 1
    root = Path(__file__).resolve().parent
    env = dict(os.environ, GOPROXY='off', GOTOOLCHAIN='local', GOSUMDB='off')
    with tempfile.TemporaryDirectory(prefix='unbound-acceptance-') as temp:
        binary = Path(temp) / 'run-source'
        try:
            subprocess.run(['go', 'build', '-o', str(binary), './cmd/run-source'], cwd=root, env=env, check=True, timeout=120)
        except (OSError, subprocess.SubprocessError) as exc:
            print(f'Runner build failed: {type(exc).__name__}', file=sys.stderr)
            return 1
        if run_suite(binary, CASES + PROJECT_CASES + COMPILED_CASES) != 0:
            return 1
        try:
            binary.chmod(0o700)
            return subprocess.run([sys.executable, '-B', str(root.parent/'tools'/'terminal_acceptance.py'), str(binary)], check=False, timeout=420).returncode
        except (OSError, subprocess.SubprocessError) as exc:
            print(f'Terminal acceptance interrupted: {type(exc).__name__}', file=sys.stderr)
            return 1


if __name__ == '__main__':
    sys.exit(main())
