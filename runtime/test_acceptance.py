import json
import subprocess
import unittest
from unittest.mock import patch
import acceptance as a


def result(status='PASS', stdout='55\n', stderr='', inactive=True, rc=0):
    return subprocess.CompletedProcess([], rc, json.dumps(dict(status=status, stdout=stdout, stderr=stderr, service_inactive=inactive)), '')


class AcceptanceTests(unittest.TestCase):
    def test_fixture_inventory(self):
        self.assertEqual(len(a.CASES), 10)
        self.assertEqual(len({c.language for c in a.CASES}), 10)
        self.assertTrue(all(c.positive and c.negative and c.diagnostic for c in a.CASES))

    def test_positive(self):
        self.assertEqual(a.verdict(result())[0], 'PASS')
        for r in (result(stdout='54\n'), result(stderr='warning'), result(rc=1), result(inactive=False)):
            self.assertEqual(a.verdict(r)[0], 'FAIL')

    def test_negative(self):
        self.assertEqual(a.verdict(result('ERROR', '', 'SyntaxError', True, 1), 'syntaxerror')[0], 'PASS')
        for r in (result(), result('ERROR', '', 'timeout', True, 1), result('ERROR', '', 'SyntaxError', False, 1), result('ERROR', '55\n', 'SyntaxError', True, 1)):
            self.assertEqual(a.verdict(r, 'SyntaxError')[0], 'FAIL')

    def test_malformed_and_blocked(self):
        for raw in ('not json', '[]', '{}', '{"status":"PASS","stdout":"55\\n","stderr":"","service_inactive":1}'):
            self.assertEqual(a.verdict(subprocess.CompletedProcess([], 0, raw, ''))[0], 'FAIL')
        self.assertEqual(a.verdict(result('BLOCKED', '', '', False, 1))[0], 'BLOCKED')

    @patch('acceptance.subprocess.run')
    def test_sequential_dispatch(self, run):
        run.side_effect = [r for c in a.CASES for r in (result(), result('ERROR', '', c.diagnostic, True, 1))]
        self.assertEqual(a.run_suite('/fixed/runner'), 0)
        self.assertEqual(run.call_count, 20)
        self.assertEqual([call.args[0][-1] for call in run.call_args_list], [c.language for c in a.CASES for _ in range(2)])

    @patch('acceptance.subprocess.run')
    def test_project_dispatch(self, run):
        run.side_effect = [r for c in a.PROJECT_CASES for r in (result(), result('ERROR', '', c.diagnostic, True, 1))]
        self.assertEqual(a.run_suite('/fixed/runner', a.PROJECT_CASES), 0)
        self.assertEqual(run.call_count, 4)
        for call in run.call_args_list:
            self.assertEqual(call.args[0][-1], 'python-project')
            bundle = json.loads(call.kwargs['input'])
            self.assertEqual(bundle['entry'], 'main.py')
            self.assertEqual(len(bundle['files']), 2)

    @patch('acceptance.subprocess.run')
    def test_compiled_dispatch(self, run):
        run.side_effect = [r for c in a.COMPILED_CASES for r in (result(), result('ERROR', '', c.diagnostic, True, 1))]
        self.assertEqual(a.run_suite('/fixed/runner', a.COMPILED_CASES), 0)
        self.assertEqual(run.call_count, 4)
        for call in run.call_args_list:
            bundle = json.loads(call.kwargs['input'])
            self.assertIn(call.args[0][-1], ('c-project', 'cpp-project'))
            self.assertEqual(len(bundle['files']), 3)

    @patch('memory_retry.time.sleep')
    @patch('acceptance.subprocess.run')
    def test_memory_retry_same_fixture(self, run, sleep):
        block = subprocess.CompletedProcess([], 1, json.dumps(dict(
            status='BLOCKED', detail='insufficient available host memory',
            stdout='', stderr='', service_inactive=False)), '')
        run.side_effect = [block, result(), result('ERROR', '', a.CASES[0].diagnostic, True, 1)]
        self.assertEqual(a.run_suite('/fixed/runner', a.CASES[:1]), 0)
        self.assertEqual(run.call_count, 3)
        self.assertEqual(run.call_args_list[0], run.call_args_list[1])
        sleep.assert_called_once_with(5)

    @patch('acceptance.subprocess.run')
    def test_stops_on_failure_or_block(self, run):
        for r in (result(inactive=False), result('BLOCKED', '', '', False, 1)):
            run.reset_mock()
            run.return_value = r
            self.assertEqual(a.run_suite('/fixed/runner'), 1)
            self.assertEqual(run.call_count, 1)


if __name__ == '__main__':
    unittest.main()
