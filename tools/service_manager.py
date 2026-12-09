#!/usr/bin/env python3
"""Manage local UNBOUND development services through the desktop user manager."""
import argparse
import fcntl
import glob
import http.client
import json
import os
from pathlib import Path
import re
import socket
import stat
import subprocess
import sys
import tempfile
import time

SERVICES = ('core', 'mail', 'workspace')
PORTS = {'core': (7071,), 'mail': (2526, 7073), 'workspace': (7074,)}
ROOT = Path(__file__).resolve().parent.parent


def unit(name):
    return 'unbound-dev-' + name + '.service'


def description(name):
    return 'UNBOUND local service manager v1: ' + name


def private_path(path, directory=False):
    p = Path(path)
    s = p.lstat()
    kind = stat.S_ISDIR if directory else stat.S_ISREG
    if not kind(s.st_mode) or s.st_uid != os.geteuid() or stat.S_IMODE(s.st_mode) != (0o700 if directory else 0o600):
        raise ValueError('unsafe private path: ' + str(p))
    return p


def unique(pattern):
    paths = sorted(glob.glob(str(pattern)))
    if len(paths) != 1:
        raise ValueError('expected exactly one existing path matching ' + str(pattern) + '; found ' + str(len(paths)))
    return Path(paths[0])


def discover(home):
    base = unique(home/'.local/share/unbound/workspaces/workspace-*/base/base.db')
    token = unique(home/'unbound-mail-sec.*/token')
    private_path(base.parent, True)
    private_path(base)
    private_path(token.parent, True)
    private_path(token)
    with token.open('rb') as f:
        raw = f.read(65)
    if not re.fullmatch(rb'[0-9a-fA-F]{64}', raw):
        raise ValueError('invalid existing mail token')
    mail = private_path(token.parent/'db', True)
    private_path(mail/'inbox.db')
    return base.parent, token, mail


def state(name):
    r = subprocess.run(['/usr/bin/systemctl', '--user', 'show', '--property=LoadState,ActiveState,Transient,Description', unit(name)], capture_output=True, text=True, timeout=10)
    fields = dict(line.split('=', 1) for line in r.stdout.splitlines() if '=' in line)
    if r.returncode in (0, 1) and fields.get('LoadState') == 'not-found' and fields.get('ActiveState') == 'inactive':
        return 'absent'
    if r.returncode or fields.get('LoadState') != 'loaded' or fields.get('Transient') != 'yes' or fields.get('Description') != description(name):
        raise ValueError('cannot verify managed unit ' + unit(name) + '; no action taken on it')
    active = fields.get('ActiveState')
    if active not in ('active', 'activating', 'deactivating', 'inactive', 'failed', 'reloading'):
        raise ValueError('unknown unit state: ' + unit(name))
    return active


def port_free(port):
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            s.bind(('127.0.0.1', port))
            return True
        except OSError:
            return False


def status():
    for name in SERVICES:
        ports = ', '.join(str(p) + (' free' if port_free(p) else ' in use') for p in PORTS[name])
        print(name + ': ' + state(name) + ' | ' + ports)


def build(directory):
    env = dict(os.environ, GOPROXY='off', GOTOOLCHAIN='local', GOSUMDB='off')
    with tempfile.TemporaryDirectory(prefix='build-', dir=directory) as temp:
        for module, target, name in [('core', '.', 'core'), ('mail', '.', 'mail'), ('base', '.', 'base'), ('runtime', './cmd/run-source', 'run-source'), ('workspace', '.', 'workspace')]:
            out = Path(temp)/name
            subprocess.run(['go', 'build', '-o', str(out), target], cwd=ROOT/module, env=env, check=True, timeout=180)
            out.chmod(0o700)
        for name in ('core', 'mail', 'base', 'run-source', 'workspace'):
            os.replace(Path(temp)/name, directory/name)


def commands(directory, base, token, mail):
    return {
        'core': [str(directory/'core'), '--port', '7071'],
        'mail': [str(directory/'mail'), '--smtp-port', '2526', '--http-port', '7073', '--data-dir', str(mail), '--token-file', str(token)],
        'workspace': [str(directory/'workspace'), '--base-bin', str(directory/'base'), '--base-dir', str(base), '--mail-token-file', str(token), '--enable-projects', '--runtime-check-bin', str(directory/'run-source'), '--enable-trusted-run'],
    }


def launch(name, argv):
    subprocess.run(['/usr/bin/systemd-run', '--user', '--collect', '--service-type=exec', '--expand-environment=no', '--unit='+unit(name), '--description='+description(name), '--property=KillMode=control-group', '--property=TimeoutStopSec=5s', '--property=UMask=0077', '--', *argv], check=True, timeout=20)


def healthy(name):
    port, path = {'core': (7071, '/api/v1/health'), 'mail': (7073, '/api/v1/inbox'), 'workspace': (7074, '/api/v1/status')}[name]
    c = http.client.HTTPConnection('127.0.0.1', port, timeout=2)
    try:
        c.request('GET', path)
        r = c.getresponse()
        if name == 'mail':
            return r.status == 401 and not port_free(2526)
        if r.status != 200:
            return False
        body = json.loads(r.read(65536))
        if name == 'core':
            return body.get('status') == 'ok' and body.get('mode') == 'local'
        cards = {x['Name']: x['Status'] for x in body['Cards']}
        return all(cards.get(k) == 'PASS' for k in ('Core', 'Base', 'Mail')) and body.get('Projects') is True
    except (OSError, ValueError, KeyError, TypeError, AttributeError, http.client.HTTPException):
        return False
    finally:
        c.close()


def wait_ready(name):
    deadline = time.monotonic() + 15
    while time.monotonic() < deadline:
        if state(name) in ('absent', 'failed', 'inactive'):
            break
        if healthy(name):
            print(name + ': READY', flush=True)
            return
        time.sleep(0.25)
    raise ValueError(name + ' readiness not verified; use status/logs; partial managed services retained')


def start(directory, home):
    if any(state(n) != 'absent' for n in SERVICES):
        raise ValueError('managed units already exist; use status or restart')
    for name in SERVICES:
        for port in PORTS[name]:
            if not port_free(port):
                raise ValueError('port ' + str(port) + ' occupied; stop the old manual server yourself; no process killed')
    base, token, mail = discover(home)
    build(directory)
    for name, argv in commands(directory, base, token, mail).items():
        launch(name, argv)
        wait_ready(name)


def stop(directory):
    states = {n: state(n) for n in SERVICES}
    if states['workspace'] != 'absent':
        r = subprocess.run([str(directory/'run-source'), '--inspect-pending'], capture_output=True, text=True, timeout=20)
        if r.returncode or json.loads(r.stdout).get('status') != 'CLEAR':
            raise ValueError('pending or active runtime job; stop refused; inspect pending state')
    for name in reversed(SERVICES):
        if states[name] != 'absent':
            subprocess.run(['/usr/bin/systemctl', '--user', 'stop', unit(name)], check=True, timeout=20)
            if state(name) not in ('absent', 'inactive'):
                raise ValueError('stop not verified: ' + name)
    print('Managed services stopped; other processes untouched.')


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('command', choices=('start', 'stop', 'restart', 'status', 'logs'))
    a = p.parse_args()
    if os.geteuid() == 0:
        sys.exit('Run as the normal desktop user, never root.')
    os.umask(0o077)
    home = Path.home()
    directory = home/'.local/share/unbound/service-manager'
    try:
        directory.mkdir(mode=0o700, parents=True, exist_ok=True)
        private_path(directory, True)
        fd = os.open(directory/'manager.lock', os.O_RDWR|os.O_CREAT|os.O_NOFOLLOW|os.O_NONBLOCK|os.O_CLOEXEC, 0o600)
        with os.fdopen(fd, 'r+b') as lock:
            s = os.fstat(lock.fileno())
            if not stat.S_ISREG(s.st_mode) or s.st_uid != os.geteuid() or stat.S_IMODE(s.st_mode) != 0o600 or s.st_nlink != 1:
                raise ValueError('invalid manager lock')
            fcntl.flock(lock, fcntl.LOCK_EX|fcntl.LOCK_NB)
            if a.command == 'status':
                status()
            elif a.command == 'logs':
                subprocess.run(['/usr/bin/journalctl', '--user', '--no-pager', '-n', '60', *[v for n in SERVICES for v in ('-u', unit(n))]], check=True, timeout=20)
            else:
                if a.command in ('stop', 'restart'):
                    stop(directory)
                if a.command in ('start', 'restart'):
                    start(directory, home)
    except (OSError, ValueError, AttributeError, subprocess.SubprocessError) as exc:
        print('CHECK: ' + str(exc) + '; use status/logs before retrying.', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
