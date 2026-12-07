"""Bind browser-test input to a trusted CI snapshot archive, without extracting it.

Checksums establish consistency, not authorship. Only use artifacts from the
same trusted build: verifying a checksum is not permission to execute downloads.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tarfile


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def digest(stream, limit):
    result, total = hashlib.sha256(), 0
    while chunk := stream.read(1 << 20):
        total += len(chunk)
        require(total <= limit, 'Snapshot file exceeds size limit')
        result.update(chunk)
    return result.hexdigest()


def file_digest(path, limit):
    require(path.is_file() and not path.is_symlink(), 'Expected a regular snapshot file')
    with path.open('rb') as stream:
        return digest(stream, limit)


def verify(archive, checksums, binary, commit):
    match = re.fullmatch(r'geko_([A-Za-z0-9][A-Za-z0-9.+_-]{0,100})_linux_amd64\.tar\.gz', archive.name)
    require(match is not None, 'Expected one Linux amd64 snapshot archive')
    require(re.fullmatch(r'[0-9a-f]{40}|[0-9a-f]{64}', commit) is not None, 'Expected source commit SHA')
    archive_hash = file_digest(archive, 256 << 20)
    require(checksums.is_file() and not checksums.is_symlink() and checksums.stat().st_size <= 1 << 20,
            'Expected bounded regular checksums file')
    entries = [line.split() for line in checksums.read_text(encoding='utf-8').splitlines()]
    matches = [entry[0] for entry in entries if len(entry) == 2 and entry[1] == archive.name]
    require(matches == [archive_hash], 'Snapshot checksum missing, duplicate or mismatched')
    binary_hash = file_digest(binary, 128 << 20)
    members, count, total = [], 0, 0
    with tarfile.open(archive, 'r:gz') as package:
        for member in package:
            count += 1
            total += member.size
            require(count <= 256 and total <= 256 << 20, 'Snapshot archive exceeds member limits')
            if member.name != 'geko':
                continue
            require(member.isfile(), 'Snapshot binary must be a regular archive member')
            with package.extractfile(member) as stream:
                members.append(digest(stream, 128 << 20))
    require(members == [binary_hash], 'Extracted binary differs from archive or binary member is missing/duplicate')
    version = match.group(1)
    result = subprocess.run([str(binary.resolve()), 'version'], capture_output=True,
                            text=True, encoding='utf-8', timeout=10)
    lines = result.stdout.splitlines()
    reported = lines[0] if lines else ''
    require(result.returncode == 0 and reported.startswith(f'Geko {version} (linux/amd64, ') and reported.endswith(')'),
            'Snapshot binary version or architecture mismatch')
    return dict(schema_version=1, scope='ci_snapshot', commit=commit,
                archive=dict(name=archive.name, sha256=archive_hash),
                binary=dict(sha256=binary_hash, version=reported))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--archive', required=True, type=Path)
    parser.add_argument('--checksums', required=True, type=Path)
    parser.add_argument('--binary', required=True, type=Path)
    parser.add_argument('--commit', required=True)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    result = verify(args.archive, args.checksums, args.binary, args.commit)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with args.output.open('x', encoding='utf-8') as output:
        output.write(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
