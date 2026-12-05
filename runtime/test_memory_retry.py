import json
import subprocess
import unittest
from unittest.mock import Mock, patch
import memory_retry as m


def blocked(**changes):
    report = dict(status='BLOCKED', detail='insufficient available host memory',
                  service_inactive=False, stdout='', stderr='')
    report.update(changes)
    return subprocess.CompletedProcess([], 1, json.dumps(report), '')


class MemoryRetryTests(unittest.TestCase):
    @patch('memory_retry.time.sleep')
    def test_recovers(self, sleep):
        passed = subprocess.CompletedProcess([], 0, '{}', '')
        invoke = Mock(side_effect=[blocked(), blocked(), passed])
        notify = Mock()
        self.assertIs(m.with_headroom_retry(invoke, notify), passed)
        self.assertEqual(invoke.call_count, 3)
        self.assertEqual(sleep.call_count, 2)
        notify.assert_called_with(2, 6, 5)

    @patch('memory_retry.time.sleep')
    def test_exhaustion(self, sleep):
        result = blocked()
        invoke, notify = Mock(return_value=result), Mock()
        self.assertIs(m.with_headroom_retry(invoke, notify), result)
        self.assertEqual(invoke.call_count, 7)
        self.assertEqual(sleep.call_count, 6)
        self.assertEqual(notify.call_count, 6)
        self.assertTrue(all(call.args == (5,) for call in sleep.call_args_list))

    @patch('memory_retry.time.sleep')
    def test_no_retry_other_results(self, sleep):
        for r in (blocked(detail='another UNBOUND source job is active'),
                  blocked(detail='previous UNBOUND job has an unresolved pending record; inspect before recovery'),
                  blocked(status='ERROR'), blocked(service_inactive=True),
                  blocked(stdout='unexpected'), blocked(stderr='unexpected'),
                  subprocess.CompletedProcess([], 1, 'bad JSON', ''),
                  subprocess.CompletedProcess([], 0, blocked().stdout, ''),
                  subprocess.CompletedProcess([], 1, blocked().stdout, 'wrapper error')):
            invoke, notify = Mock(return_value=r), Mock()
            self.assertIs(m.with_headroom_retry(invoke, notify), r)
            invoke.assert_called_once_with()
            notify.assert_not_called()
        sleep.assert_not_called()

    @patch('memory_retry.time.sleep')
    def test_interruption_propagates(self, sleep):
        invoke = Mock(side_effect=subprocess.TimeoutExpired('runner', 90))
        with self.assertRaises(subprocess.TimeoutExpired):
            m.with_headroom_retry(invoke, Mock())
        sleep.assert_not_called()


if __name__ == '__main__':
    unittest.main()
