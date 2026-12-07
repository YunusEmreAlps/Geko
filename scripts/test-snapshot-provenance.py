"""Checks binding browser evidence to its snapshot archive."""
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import subprocess
import tarfile
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('provenance', Path(__file__).with_name('snapshot-provenance.py'))
provenance = importlib.util.module_from_spec(spec)
spec.loader.exec_module(provenance)


class SnapshotProvenanceTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name)
        self.archive = self.root / 'geko_0.2.0-SNAPSHOT-test_linux_amd64.tar.gz'
        self.binary = self.root / 'geko'
        self.binary.write_bytes(b'fixture binary')
        self.checksums = self.root / 'checksums.txt'
        self.make_archive()

    def make_archive(self, duplicate=False, link=False):
        with tarfile.open(self.archive, 'w:gz') as archive:
            for _ in range(2 if duplicate else 1):
                info = tarfile.TarInfo('geko')
                info.size = len(self.binary.read_bytes())
                if link:
                    info.type, info.linkname, info.size = tarfile.SYMTYPE, '../outside', 0
                archive.addfile(info, None if link else io.BytesIO(self.binary.read_bytes()))
        digest = hashlib.sha256(self.archive.read_bytes()).hexdigest()
        self.checksums.write_text(f'{digest}  {self.archive.name}\n', encoding='utf-8')

    def invoke(self, version='Geko 0.2.0-SNAPSHOT-test (linux/amd64, go1.26.11)'):
        with patch.object(provenance.subprocess, 'run', return_value=subprocess.CompletedProcess([], 0, version + '\n', '')):
            return provenance.verify(self.archive, self.checksums, self.binary, 'a' * 40)

    def test_records_archive_and_binary_identity_without_claiming_browser_success(self):
        result = self.invoke()
        self.assertEqual(result['scope'], 'ci_snapshot')
        self.assertEqual(result['commit'], 'a' * 40)
        self.assertEqual(result['archive']['sha256'], hashlib.sha256(self.archive.read_bytes()).hexdigest())
        self.assertEqual(result['binary']['sha256'], hashlib.sha256(self.binary.read_bytes()).hexdigest())
        self.assertNotIn('browser_execution_verified', result)

    def test_accepts_real_version_output_with_vcs_details(self):
        header = 'Geko 0.2.0-SNAPSHOT-test (linux/amd64, go1.26.11)'
        result = self.invoke(header + '\nvcs.revision=' + 'a' * 40 + '\nvcs.modified=true')
        self.assertEqual(result['binary']['version'], header)

    def test_checksum_failure_never_executes_binary(self):
        for body in ['', '0' * 64 + '  ' + self.archive.name, self.checksums.read_text() * 2]:
            with self.subTest(body=body):
                self.checksums.write_text(body, encoding='utf-8')
                with patch.object(provenance.subprocess, 'run') as run:
                    with self.assertRaises(RuntimeError):
                        provenance.verify(self.archive, self.checksums, self.binary, 'a' * 40)
                run.assert_not_called()

    def test_changed_binary_is_not_executed(self):
        self.binary.write_bytes(b'other binary')
        with patch.object(provenance.subprocess, 'run') as run:
            with self.assertRaises(RuntimeError):
                provenance.verify(self.archive, self.checksums, self.binary, 'a' * 40)
        run.assert_not_called()

    def test_rejects_duplicate_or_link_binary_member(self):
        for options in [dict(duplicate=True), dict(link=True)]:
            with self.subTest(options=options):
                self.make_archive(**options)
                with self.assertRaises(RuntimeError):
                    self.invoke()

    def test_rejects_version_architecture_and_process_failure(self):
        for version in ['Geko dev (linux/amd64, go1.26.11)', 'Geko 0.2.0-SNAPSHOT-test (linux/arm64, go1.26.11)']:
            with self.subTest(version=version), self.assertRaises(RuntimeError):
                self.invoke(version)
        with patch.object(provenance.subprocess, 'run', return_value=subprocess.CompletedProcess([], 1, '', '')):
            with self.assertRaises(RuntimeError):
                provenance.verify(self.archive, self.checksums, self.binary, 'a' * 40)

    def test_cli_records_identity_and_refuses_overwrite(self):
        output = self.root / 'results' / 'snapshot-provenance.json'
        args = ['snapshot-provenance.py', '--archive', str(self.archive),
                '--checksums', str(self.checksums), '--binary', str(self.binary),
                '--commit', 'a' * 40, '--output', str(output)]
        with patch.object(provenance, 'verify', return_value={'scope': 'ci_snapshot'}), patch('sys.argv', args):
            provenance.main()
            original = output.read_bytes()
            with self.assertRaises(FileExistsError):
                provenance.main()
        self.assertEqual(json.loads(original), {'scope': 'ci_snapshot'})
        self.assertEqual(output.read_bytes(), original)


if __name__ == '__main__':
    unittest.main()
