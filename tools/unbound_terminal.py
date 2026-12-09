#!/usr/bin/env python3
"""Local trusted UNBOUND command interface. No HTTP shell or PTY."""
import argparse
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import sys
import tempfile
import unicodedata

ADAPTERS = {'.py':'python', '.js':'quickjs', '.c':'tcc', '.cpp':'cpp', '.ts':'typescript', '.sql':'sql', '.rs':'rust', '.go':'go', '.java':'java', '.php':'php'}
NAME = re.compile(r'[A-Za-z_][A-Za-z0-9_]{0,63}\.(py|c|cpp|h|hpp)\Z')
PROJECT_MODES = {
    '.py': ('python-project', {'.py'}),
    '.c': ('c-project', {'.c', '.h'}),
    '.cpp': ('cpp-project', {'.cpp', '.h', '.hpp'}),
}
MAX_FILE = 64 * 1024
MAX_INPUT = 8 * 1024
MAX_TOTAL = 256 * 1024
MAX_FILES = 16


def read_text(path, limit):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | os.O_CLOEXEC)
    with os.fdopen(fd, 'rb') as f:
        if not stat.S_ISREG(os.fstat(f.fileno()).st_mode):
            raise ValueError('expected a regular file')
        raw = f.read(limit + 1)
    if len(raw) > limit or b'\0' in raw:
        raise ValueError('file exceeds limit or contains NUL')
    return raw.decode('utf-8', errors='strict')


def project_payload(entry, program_input):
    entry = Path(entry)
    if not NAME.fullmatch(entry.name) or entry.suffix not in PROJECT_MODES:
        raise ValueError('entry must be an identifier-named .py, .c or .cpp file')
    _, extensions = PROJECT_MODES[entry.suffix]
    if len(program_input.encode('utf-8')) > MAX_INPUT or '\0' in program_input:
        raise ValueError('program input exceeds 8 KiB or contains NUL')
    files = []
    total = 0
    with os.scandir(entry.parent) as items:
        for item in items:
            if Path(item.name).suffix not in extensions:
                continue
            if not NAME.fullmatch(item.name) or len(files) >= MAX_FILES:
                raise ValueError('invalid project filename or more than 16 files')
            source = read_text(item.path, MAX_FILE)
            total += len(source.encode('utf-8'))
            if total > MAX_TOTAL:
                raise ValueError('project exceeds 256 KiB source limit')
            files.append({'name':item.name, 'source':source})
    if entry.name not in {f['name'] for f in files}:
        raise ValueError('entry file missing')
    files.sort(key=lambda f: f['name'])
    return json.dumps({'entry':entry.name, 'files':files, 'input':program_input}, ensure_ascii=True)


def runner_path(path):
    if not path or not os.path.isabs(path):
        raise ValueError('provide an absolute trusted runner path using --runner or UNBOUND_RUNNER')
    p = Path(path).resolve(strict=True)
    mode = p.stat().st_mode
    if not stat.S_ISREG(mode) or not mode & 0o111 or mode & 0o022:
        raise ValueError('runner must be a regular executable not writable by group/others')
    return str(p)


def safe_text(text):
    # Never interpret guest terminal escape/control sequences.
    return ''.join(c if c in '\n\t' or not unicodedata.category(c).startswith('C') else ascii(c)[1:-1] for c in text)


def invoke(binary, args, payload=None):
    result = subprocess.run([binary, *args], input=payload if payload is not None else '', text=True, encoding='utf-8', errors='replace', capture_output=True, timeout=90, cwd='/tmp')
    try:
        report = json.loads(result.stdout)
    except ValueError:
        print('CHECK: invalid runner response; inspect pending state.', file=sys.stderr)
        if result.stderr:
            print(safe_text(result.stderr[:16384]), file=sys.stderr)
        return 1
    if not isinstance(report, dict) or type(report.get('service_inactive')) is not bool or not isinstance(report.get('status'), str):
        print('CHECK: malformed runner report.', file=sys.stderr)
        return 1
    if args == ['--inspect-pending']:
        print(json.dumps(report, indent=2, ensure_ascii=True))
        return 0 if result.returncode == 0 and report['status'] == 'CLEAR' else 1
    if any(not isinstance(report.get(k), str) or len(report[k]) > 16384 for k in ('stdout','stderr')):
        print('CHECK: malformed runner output.', file=sys.stderr)
        return 1
    sys.stdout.write(safe_text(report['stdout']))
    sys.stderr.write(safe_text(report['stderr']))
    print('\n[UNBOUND] '+safe_text(report['status'])+' | service inactive verified: '+str(report['service_inactive']).lower(), file=sys.stderr)
    if isinstance(report.get('detail'),str):
        print(safe_text(report['detail'][:1024]), file=sys.stderr)
    return 0 if result.returncode == 0 and report['status'] == 'PASS' and report['service_inactive'] else 1


def interactive_exec(binary, entry):
    if Path(entry).suffix != '.py':
        raise ValueError('interactive pilot supports Python projects only')
    payload = project_payload(entry, '').encode('utf-8')
    # Anonymous temporary file disappears when the runner closes the descriptor.
    with tempfile.TemporaryFile(mode='w+b', dir='/tmp') as manifest:
        manifest.write(payload)
        manifest.flush()
        manifest.seek(0)
        os.set_inheritable(manifest.fileno(), True)
        os.execv(binary, [binary, '--trusted-interactive-fd', str(manifest.fileno())])


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--runner', default=os.environ.get('UNBOUND_RUNNER'))
    sub = p.add_subparsers(dest='command', required=True)
    sub.add_parser('languages')
    sub.add_parser('status')
    run = sub.add_parser('run', help='run one trusted source file')
    run.add_argument('--trusted', action='store_true', required=True)
    run.add_argument('file')
    project = sub.add_parser('project', help='run flat Python, C or C++ project; compiled mode links all selected-language sources')
    project.add_argument('--trusted', action='store_true', required=True)
    project.add_argument('entry')
    live = sub.add_parser('interactive', help='trusted Python project with live line input/output, not a PTY')
    live.add_argument('--trusted', action='store_true', required=True)
    live.add_argument('entry')
    inputs = project.add_mutually_exclusive_group()
    inputs.add_argument('--input', default='')
    inputs.add_argument('--input-file')
    a = p.parse_args(argv)
    if a.command == 'languages':
        for ext, adapter in ADAPTERS.items():
            print(ext, adapter)
        print('python-project, c-project, cpp-project: flat source projects with pre-supplied input')
        print('interactive: Python project with live line input/output')
        return 0
    if os.geteuid() == 0:
        print('Run as a normal desktop user, never root.', file=sys.stderr)
        return 1
    try:
        binary = runner_path(a.runner)
        if a.command == 'status':
            return invoke(binary, ['--inspect-pending'])
        if a.command == 'run':
            adapter = ADAPTERS.get(Path(a.file).suffix.lower())
            if not adapter:
                raise ValueError('unsupported source extension')
            source = read_text(a.file, MAX_FILE)
            if not source:
                raise ValueError('empty source')
            return invoke(binary, ['--trusted',adapter], source)
        if a.command == 'interactive':
            interactive_exec(binary, a.entry)
            return 0
        program_input = read_text(a.input_file, MAX_INPUT) if a.input_file else a.input
        payload = project_payload(a.entry, program_input)
        return invoke(binary, ['--trusted',PROJECT_MODES[Path(a.entry).suffix][0]], payload)
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        print('CHECK: '+safe_text(str(exc))[:1024]+'; no retry attempted.', file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        print('\nInterrupted; inspect pending state before retrying.', file=sys.stderr)
        return 130


if __name__ == '__main__':
    sys.exit(main())
