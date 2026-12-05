#!/usr/bin/env python3
"""Four sequential CLI checks using an already-built trusted runner."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile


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
        except (OSError, ValueError, AttributeError, subprocess.TimeoutExpired) as exc:
            print('Terminal acceptance stopped: '+str(exc), file=sys.stderr)
            return 1
    print('Terminal acceptance: 4/4 PASS', flush=True)
    return 0


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('Usage: terminal_acceptance.py ABSOLUTE_RUNNER')
    sys.exit(main(sys.argv[1]))
