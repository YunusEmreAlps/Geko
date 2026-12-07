"""Contract tests for the optional offline package walkthrough."""
import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('walkthrough', Path(__file__).with_name('agent-walkthrough.py'))
walkthrough = importlib.util.module_from_spec(spec)
spec.loader.exec_module(walkthrough)


class EvidenceWalkthroughTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.work = Path(self.directory.name)
        self.report = self.work / 'baseline'
        self.report.mkdir()
        self.snapshot = {'run_id': 'a' * 32}
        self.status = {'telemetry_status': 'available', 'failures': 1}

    def response(self, mode, **changes):
        manifest = dict(format='geko.evidence/v1', run_id=self.snapshot['run_id'],
                        report_status='available', listed_failures=1, exported_traces=1,
                        trace_redaction='strict', comparison_included=False)
        manifest.update(changes)
        return subprocess.CompletedProcess([], 0, json.dumps(dict(mode=mode, manifest=manifest,
            integrity_verified=mode == 'inspect', privacy_verified=False)), '')

    def invoke(self):
        return walkthrough.package_evidence(Path('geko'), self.work, self.report,
                                             {}, self.snapshot, self.status)

    def test_runs_all_stages_and_keeps_summary_outside_package(self):
        with patch.object(walkthrough.subprocess, 'run', side_effect=[self.response(m) for m in ('preview', 'pack', 'inspect')]) as run:
            result = self.invoke()
        self.assertEqual([call.args[0][2] for call in run.call_args_list], ['preview', 'pack', 'inspect'])
        self.assertTrue(result['integrity_verified'])
        self.assertFalse(result['privacy_verified'])
        self.assertTrue((self.report / 'evidence-package.json').is_file())

    def test_failed_preview_stops_before_creating_package(self):
        with patch.object(walkthrough.subprocess, 'run', return_value=subprocess.CompletedProcess([], 1, '', 'bad input')) as run:
            with self.assertRaises(RuntimeError):
                self.invoke()
        self.assertEqual(run.call_count, 1)
        self.assertFalse((self.report / 'evidence-package.json').exists())

    def test_existing_destination_is_preserved(self):
        destination = self.work / 'baseline-package'
        destination.mkdir()
        (destination / 'keep.txt').write_text('keep', encoding='utf-8')
        with patch.object(walkthrough.subprocess, 'run') as run:
            with self.assertRaises(RuntimeError):
                self.invoke()
        run.assert_not_called()
        self.assertEqual((destination / 'keep.txt').read_text(encoding='utf-8'), 'keep')

    def test_timeout_does_not_publish_success_summary(self):
        with patch.object(walkthrough.subprocess, 'run', side_effect=subprocess.TimeoutExpired('geko', 60)):
            with self.assertRaises(subprocess.TimeoutExpired):
                self.invoke()
        self.assertFalse((self.report / 'evidence-package.json').exists())

    def test_rejects_mismatched_run_counts_and_policy(self):
        for change in ({'run_id': 'b' * 32}, {'listed_failures': 0}, {'exported_traces': 0}, {'trace_redaction': 'best_effort'}, {'comparison_included': True}):
            with self.subTest(change=change), patch.object(walkthrough.subprocess, 'run', return_value=self.response('preview', **change)):
                with self.assertRaises(RuntimeError):
                    self.invoke()

    def test_inspect_must_verify_integrity_without_claiming_privacy(self):
        for field, value in [('integrity_verified', False), ('privacy_verified', True)]:
            response = self.response('inspect')
            body = json.loads(response.stdout)
            body[field] = value
            response.stdout = json.dumps(body)
            with self.subTest(field=field), patch.object(walkthrough.subprocess, 'run', side_effect=[self.response('preview'), self.response('pack'), response]):
                with self.assertRaises(RuntimeError):
                    self.invoke()
            self.assertFalse((self.report / 'evidence-package.json').exists())


if __name__ == '__main__':
    unittest.main()
