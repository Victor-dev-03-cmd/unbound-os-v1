#!/usr/bin/env python3
"""Ten sequential CLI checks using an already-built trusted runner."""
import json
import os
from pathlib import Path
import subprocess
import select
import time
import sys
import tempfile


def interactive_check(command, entry, answer, eof_marker=b'EOFError'):
    # Do not feed stdin until the real program prompt has arrived.
    with subprocess.Popen(command+['interactive','--trusted',str(entry)], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE) as p:
        try:
            prefix = bytearray()
            deadline = time.monotonic() + 15
            while not prefix.endswith(b'Number? '):
                remaining = deadline - time.monotonic()
                if remaining <= 0 or not select.select([p.stdout], [], [], remaining)[0]:
                    raise ValueError('interactive prompt did not arrive before input')
                chunk = os.read(p.stdout.fileno(), 4096)
                if not chunk or len(prefix)+len(chunk)>16384:
                    raise ValueError('interactive prompt missing or output exceeded limit')
                prefix.extend(chunk)
            if prefix != b'Number? ':
                raise ValueError('unexpected interactive prompt')
            if answer is not None:
                p.stdin.write(answer)
                p.stdin.flush()
            p.stdin.close()
            p.stdin = None
            out, err = p.communicate(timeout=85)
            if answer is not None:
                ok = p.returncode == 0 and out == b'55\n' and b'[UNBOUND] PASS | service inactive verified: true' in err
            else:
                ok = p.returncode == 1 and not out and eof_marker in err and b'[UNBOUND] ERROR | service inactive verified: true' in err
            if not ok:
                raise ValueError('interactive result not verified: '+repr(err[:300]))
        except BaseException:
            if p.poll() is None:
                p.terminate()
                try:
                    p.communicate(timeout=85)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.communicate()
            raise


def main(binary):
    if os.geteuid() == 0:
        print('Run as a normal desktop user.', file=sys.stderr)
        return 1
    cli = Path(__file__).resolve().with_name('unbound_terminal.py')
    command = [sys.executable, '-B', str(cli), '--runner', str(Path(binary).resolve(strict=True))]
    with tempfile.TemporaryDirectory(prefix='unbound-terminal-check-') as d:
        root = Path(d)
        main_file = root/'main.py'
        main_file.write_text('print(42)\n', encoding='utf-8')
        def call(*args):
            return subprocess.run(command+list(args), capture_output=True, text=True, encoding='utf-8', errors='replace', timeout=100)
        try:
            r = call('status')
            if r.returncode or json.loads(r.stdout).get('status') != 'CLEAR':
                raise ValueError('terminal status not CLEAR')
            print('terminal status PASS', flush=True)
            r = call('run', '--trusted', str(main_file))
            if r.returncode or r.stdout != '42\n' or '[UNBOUND] PASS | service inactive verified: true' not in r.stderr:
                raise ValueError('terminal single-file check failed: '+repr(r.stderr[:300]))
            print('terminal single-file PASS', flush=True)
            main_file.write_text('from helper import x\nprint(x + int(input()))\n', encoding='utf-8')
            (root/'helper.py').write_text('x = 48\n', encoding='utf-8')
            stdin = root/'input.txt'; stdin.write_text('7\n', encoding='utf-8')
            r = call('project', '--trusted', str(main_file), '--input-file', str(stdin))
            if r.returncode or r.stdout != '55\n' or '[UNBOUND] PASS | service inactive verified: true' not in r.stderr:
                raise ValueError('terminal project check failed: '+repr(r.stderr[:300]))
            print('terminal project input PASS', flush=True)
            r = call('project', '--trusted', str(main_file))
            if r.returncode != 1 or r.stdout or 'EOFError' not in r.stderr or '[UNBOUND] ERROR | service inactive verified: true' not in r.stderr:
                raise ValueError('terminal missing-input check failed: '+repr(r.stderr[:300]))
            print('terminal missing-input PASS', flush=True)
            main_file.write_text('from helper import x\nprint(x + int(input("Number? ")))\n', encoding='utf-8')
            interactive_check(command, main_file, b'7\n')
            print('terminal interactive prompt/input PASS', flush=True)
            interactive_check(command, main_file, None)
            print('terminal interactive EOF PASS', flush=True)
            for ext in ('c', 'cpp'):
                entry = root/('main.'+ext)
                entry.write_text('#include <stdio.h>\n#include "helper.h"\nint main(void){int n;printf("Number? ");fflush(stdout);if(scanf("%d",&n)!=1){fputs("INPUT_EOF\\n",stderr);return 1;}printf("%d\\n",value()+n);return 0;}\n', encoding='utf-8')
                (root/('helper.'+ext)).write_text('#include "helper.h"\nint value(void){return 48;}\n', encoding='utf-8')
                (root/'helper.h').write_text('int value(void);\n', encoding='utf-8')
                interactive_check(command, entry, b'7\n')
                print('terminal '+ext+' interactive prompt/input PASS', flush=True)
                interactive_check(command, entry, None, b'INPUT_EOF')
                print('terminal '+ext+' interactive EOF PASS', flush=True)
        except (OSError, ValueError, AttributeError, subprocess.TimeoutExpired) as exc:
            print('Terminal acceptance stopped: '+str(exc), file=sys.stderr)
            return 1
    print('Terminal acceptance: 10/10 PASS', flush=True)
    return 0


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('Usage: terminal_acceptance.py ABSOLUTE_RUNNER')
    sys.exit(main(sys.argv[1]))
