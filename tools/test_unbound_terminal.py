import contextlib
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch
import unbound_terminal as u


class TerminalTests(unittest.TestCase):
    def test_project(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root/'main.py').write_text('import helper', encoding='utf-8')
            (root/'helper.py').write_text('x=48', encoding='utf-8')
            (root/'index.html').write_text('ignored', encoding='utf-8')
            b = json.loads(u.project_payload(root/'main.py', '7\n'))
            self.assertEqual(b, {'entry':'main.py','files':[{'name':'helper.py','source':'x=48'},{'name':'main.py','source':'import helper'}],'input':'7\n'})
            with self.assertRaises(ValueError):
                u.project_payload(root/'missing.py','')
            with self.assertRaises(ValueError):
                u.project_payload(root/'main.py','x'*(u.MAX_INPUT+1))
            (root/'link.py').symlink_to(root/'helper.py')
            with self.assertRaises(OSError):
                u.project_payload(root/'main.py','')

    @patch('unbound_terminal.os.geteuid', return_value=1000)
    @patch('unbound_terminal.runner_path', return_value='/fixed/runner')
    @patch('unbound_terminal.invoke', return_value=0)
    def test_compiled_project(self, invoke, runner, uid):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root/'main.c').write_text('main')
            (root/'helper.c').write_text('helper')
            (root/'helper.h').write_text('header')
            (root/'main.cpp').write_text('cpp')
            (root/'helper.hpp').write_text('cpp header')
            self.assertEqual(u.main(['project','--trusted',str(root/'main.c'),'--input','7']),0)
            self.assertEqual(invoke.call_args.args[1], ['--trusted','c-project'])
            self.assertEqual([f['name'] for f in json.loads(invoke.call_args.args[2])['files']], ['helper.c','helper.h','main.c'])
            self.assertEqual(u.main(['project','--trusted',str(root/'main.cpp')]),0)
            self.assertEqual(invoke.call_args.args[1], ['--trusted','cpp-project'])
            self.assertEqual([f['name'] for f in json.loads(invoke.call_args.args[2])['files']], ['helper.h','helper.hpp','main.cpp'])
            with self.assertRaises(ValueError):
                u.project_payload(root/'helper.h','')

    @patch('unbound_terminal.os.geteuid', return_value=1000)
    @patch('unbound_terminal.runner_path', return_value='/fixed/runner')
    @patch('unbound_terminal.os.execv')
    def test_interactive_dispatch(self, execute, runner, uid):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root/'main.py').write_text('print(input())')
            (root/'helper.py').write_text('x=48')
            def check(binary, args):
                self.assertEqual(binary, '/fixed/runner')
                self.assertEqual(args[:2], [binary, '--trusted-interactive-fd'])
                fd = int(args[2])
                self.assertTrue(os.get_inheritable(fd))
                self.assertEqual(os.fstat(fd).st_nlink, 0)
                b = json.loads(os.read(fd, 65536))
                self.assertEqual(b['entry'], 'main.py')
                self.assertEqual(b['input'], '')
                self.assertEqual(len(b['files']), 2)
            execute.side_effect = check
            self.assertEqual(u.main(['interactive','--trusted',str(root/'main.py')]), 0)
            execute.assert_called_once()
            with contextlib.redirect_stderr(io.StringIO()):
                self.assertEqual(u.main(['interactive','--trusted',str(root/'main.h')]), 1)
            with contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
                u.main(['interactive',str(root/'main.py')])

    @patch('unbound_terminal.os.geteuid', return_value=1000)
    @patch('unbound_terminal.runner_path', return_value='/fixed/runner')
    @patch('unbound_terminal.os.execv')
    def test_interactive_compiled_dispatch(self, execute, runner, uid):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            for ext in ('c', 'cpp'):
                (root/('main.'+ext)).write_text('main')
                (root/('helper.'+ext)).write_text('helper')
            (root/'helper.h').write_text('header')
            def check(binary, args):
                self.assertEqual(args[:2], [binary, '--trusted-interactive-fd'])
                b = json.loads(os.read(int(args[2]), 65536))
                ext = Path(b['entry']).suffix
                self.assertEqual(b['input'], '')
                self.assertEqual([f['name'] for f in b['files']], ['helper'+ext, 'helper.h', 'main'+ext])
            execute.side_effect = check
            for ext in ('c', 'cpp'):
                self.assertEqual(u.main(['interactive','--trusted',str(root/('main.'+ext))]), 0)
            self.assertEqual(execute.call_count, 2)

    def test_file_limits(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)/'file'
            for content in (b'x'*9, b'\0', b'\xff'):
                p.write_bytes(content)
                with self.assertRaises(ValueError):
                    u.read_text(p,8)
            p.unlink()
            os.mkfifo(p)
            with self.assertRaises(ValueError):
                u.read_text(p,8)

    def test_runner_permissions(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)/'runner';p.write_text('test');p.chmod(0o700)
            self.assertEqual(u.runner_path(str(p)), str(p))
            p.chmod(0o777)
            with self.assertRaises(ValueError):
                u.runner_path(str(p))
            with self.assertRaises(ValueError):
                u.runner_path('relative')

    def test_terminal_control_escape(self):
        self.assertEqual(u.safe_text('\x1b[31mA\r\n\t'), r'\x1b[31mA\r'+'\n\t')

    def test_subprocess_report(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)/'runner'
            p.write_text('#!/bin/sh\n[ "$1" = --trusted ] && [ "$2" = python ] || exit 2\nIFS= read -r line\n[ "$line" = "print(42)" ] || exit 2\nprintf \'%s\\n\' \'{"status":"PASS","stdout":"42\\n","stderr":"","service_inactive":true}\'\n')
            p.chmod(0o700)
            with contextlib.redirect_stdout(io.StringIO()) as out, contextlib.redirect_stderr(io.StringIO()) as err:
                self.assertEqual(u.invoke(str(p),['--trusted','python'],'print(42)\n'),0)
            self.assertEqual(out.getvalue(),'42\n')
            self.assertIn('inactive verified: true',err.getvalue())
        for report in ({'status':'PASS','stdout':'42','stderr':'','service_inactive':False}, [], {'status':'PASS'}):
            with patch('unbound_terminal.subprocess.run',return_value=subprocess.CompletedProcess([],0,json.dumps(report),'')), contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
                self.assertEqual(u.invoke('/fake',['--trusted','python'],'x'),1)

    def test_explicit_trust_required(self):
        with contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit) as e:
            u.main(['run','main.py'])
        self.assertEqual(e.exception.code,2)

    @patch('unbound_terminal.os.geteuid',return_value=1000)
    @patch('unbound_terminal.runner_path',return_value='/fixed/runner')
    @patch('unbound_terminal.invoke',return_value=0)
    def test_dispatch(self,invoke,runner,uid):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d)/'main.py';p.write_text('print(42)')
            self.assertEqual(u.main(['run','--trusted',str(p)]),0)
            invoke.assert_called_with('/fixed/runner',['--trusted','python'],'print(42)')
            self.assertEqual(u.main(['project','--trusted',str(p),'--input','7']),0)
            self.assertEqual(invoke.call_args.args[1],['--trusted','python-project'])
            self.assertEqual(json.loads(invoke.call_args.args[2])['input'],'7')
            self.assertEqual(u.main(['status']),0)
            invoke.assert_called_with('/fixed/runner',['--inspect-pending'])


if __name__ == '__main__':
    unittest.main()
