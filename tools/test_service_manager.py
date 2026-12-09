import json
from pathlib import Path
import socket
import subprocess
import tempfile
import unittest
from unittest.mock import patch, call
import service_manager as m


class ServiceTests(unittest.TestCase):
    def test_discover_existing_only(self):
        with tempfile.TemporaryDirectory() as d:
            home = Path(d)
            base = home/'.local/share/unbound/workspaces/workspace-one/base'
            mail = home/'unbound-mail-sec.one'
            base.mkdir(parents=True, mode=0o700)
            mail.mkdir(mode=0o700)
            (mail/'db').mkdir(mode=0o700)
            for p, data in [(base/'base.db', b'database'), (mail/'db/inbox.db', b'inbox'), (mail/'token', b'a'*64)]:
                p.write_bytes(data)
                p.chmod(0o600)
            self.assertEqual(m.discover(home), (base, mail/'token', mail/'db'))
            self.assertEqual((base/'base.db').read_bytes(), b'database')
            (mail/'token').chmod(0o644)
            with self.assertRaises(ValueError):
                m.discover(home)
            (mail/'token').chmod(0o600)
            other = home/'unbound-mail-sec.two'
            other.mkdir()
            (other/'token').touch()
            with self.assertRaises(ValueError):
                m.discover(home)

    @patch('service_manager.subprocess.run')
    def test_managed_identity(self, run):
        run.return_value = subprocess.CompletedProcess([], 1, 'LoadState=not-found\nActiveState=inactive\n', '')
        self.assertEqual(m.state('core'), 'absent')
        run.return_value = subprocess.CompletedProcess([], 0, 'LoadState=loaded\nActiveState=active\nTransient=yes\nDescription='+m.description('core')+'\n', '')
        self.assertEqual(m.state('core'), 'active')
        for result in [subprocess.CompletedProcess([], 1, '', 'no bus'), subprocess.CompletedProcess([], 0, 'LoadState=loaded\nActiveState=active\nTransient=no\n', '')]:
            run.return_value = result
            with self.assertRaises(ValueError):
                m.state('core')

    def test_port_conflict(self):
        with socket.socket() as s:
            s.bind(('127.0.0.1', 0))
            s.listen()
            self.assertFalse(m.port_free(s.getsockname()[1]))

    @patch('service_manager.build')
    @patch('service_manager.port_free', return_value=False)
    @patch('service_manager.state', return_value='absent')
    def test_start_refuses_occupied_port(self, state, port, build):
        with self.assertRaisesRegex(ValueError, 'occupied'):
            m.start(Path('/private'), Path('/home/test'))
        build.assert_not_called()

    @patch('service_manager.wait_ready')
    @patch('service_manager.launch')
    @patch('service_manager.build')
    @patch('service_manager.discover', return_value=(Path('/base'), Path('/token'), Path('/mail')))
    @patch('service_manager.port_free', return_value=True)
    @patch('service_manager.state', return_value='absent')
    def test_start_order(self, state, port, discover, build, launch, ready):
        d = Path('/private')
        m.start(d, Path('/home/test'))
        self.assertEqual([x.args[0] for x in launch.call_args_list], list(m.SERVICES))
        self.assertEqual(ready.call_args_list, [call(n) for n in m.SERVICES])
        self.assertIn('--enable-trusted-run', launch.call_args_list[-1].args[1])
        self.assertNotIn('--demo-otp', launch.call_args_list[-1].args[1])
        self.assertIn('/base', launch.call_args_list[-1].args[1])

    @patch('service_manager.subprocess.run')
    @patch('service_manager.state', return_value='active')
    def test_stop_refuses_pending(self, state, run):
        run.return_value = subprocess.CompletedProcess([], 1, json.dumps({'status':'PENDING'}), '')
        with self.assertRaisesRegex(ValueError, 'pending'):
            m.stop(Path('/private'))
        run.assert_called_once()
        self.assertEqual(run.call_args.args[0], ['/private/run-source', '--inspect-pending'])

    @patch('service_manager.subprocess.run')
    @patch('service_manager.state', side_effect=['active']*3+['absent']*3)
    def test_stop_order(self, state, run):
        run.return_value = subprocess.CompletedProcess([], 0, json.dumps({'status':'CLEAR'}), '')
        m.stop(Path('/private'))
        self.assertEqual([x.args[0][-1] for x in run.call_args_list[1:]], [m.unit(n) for n in reversed(m.SERVICES)])

    @patch('service_manager.http.client.HTTPConnection')
    def test_workspace_health(self, connect):
        response = connect.return_value.getresponse.return_value
        response.status = 200
        response.read.return_value = json.dumps({'Projects':True, 'Cards':[{'Name':n,'Status':'PASS'} for n in ('Core','Base','Mail')]}).encode()
        self.assertTrue(m.healthy('workspace'))
        response.read.return_value = b'{"Projects":true,"Cards":[]}'
        self.assertFalse(m.healthy('workspace'))


if __name__ == '__main__':
    unittest.main()
