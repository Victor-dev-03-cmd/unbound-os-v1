"""Bounded retries for the runner's exact pre-launch memory admission block."""
import json
import time

RETRIES = 6
INTERVAL = 5


def is_headroom_block(result):
    if result.returncode != 1 or result.stderr != '':
        return False
    try:
        report = json.loads(result.stdout)
    except (TypeError, ValueError):
        return False
    return (isinstance(report, dict)
            and report.get('status') == 'BLOCKED'
            and report.get('detail') == 'insufficient available host memory'
            and report.get('service_inactive') is False
            and report.get('stdout') == ''
            and report.get('stderr') == '')


def with_headroom_retry(invoke, notify):
    """Never retry an execution error, uncertain cleanup, or other block."""
    for attempt in range(RETRIES + 1):
        result = invoke()
        if attempt == RETRIES or not is_headroom_block(result):
            return result
        notify(attempt + 1, RETRIES, INTERVAL)
        time.sleep(INTERVAL)
