import assert from 'node:assert/strict';
import {test} from 'node:test';
import {mkdtempSync, writeFileSync, readFileSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, isAbsolute} from 'node:path';
import {fileURLToPath} from 'node:url';
import {spawnSync} from 'node:child_process';
import {packageActionEvidence} from './action-evidence.mjs';

const runID = 'a'.repeat(32);
const modes = ['preview', 'pack', 'inspect'];
function fixture(t, failures = 1) {
  const dir = mkdtempSync(join(tmpdir(), 'geko-action-evidence-'));
  t.after(() => rmSync(dir, {recursive: true, force: true}));
  writeFileSync(join(dir, 'report.json'), JSON.stringify({run_id: runID,
    telemetry_status: 'available', failures, limit: 25, truncated: false}));
  writeFileSync(join(dir, 'report.md'), 'Observed failures');
  return {requested: 'true', binary: '/path with spaces/geko', reportDirectory: dir, tempDirectory: dir,
    telemetryStatus: 'available', runID, failures: String(failures)};
}
function response(mode, failures = 1, change = {}) {
  return JSON.stringify({mode, integrity_verified: mode === 'inspect', privacy_verified: false,
    manifest: {format: 'geko.evidence/v1', run_id: runID, report_status: 'available',
      listed_failures: failures, exported_traces: failures, trace_redaction: 'strict',
      metadata_redaction: 'as_captured', coverage: 'retained_only',
      run_membership: 'report_declared', test_results: 'not_included', comparison_included: false}, ...change});
}

test('default off performs no filesystem or subprocess work', () => {
  for (const requested of [undefined, '', 'false']) {
    assert.deepEqual(packageActionEvidence({requested}, () => assert.fail('no process')),
      {status: 'not_requested'});
  }
});

test('only sequential strict preview, pack and verified inspect publish a new path', t => {
  const options = fixture(t);
  const paths = [];
  for (let attempt = 0; attempt < 2; attempt++) {
    const calls = [];
    const result = packageActionEvidence(options, (binary, args, config) => {
      calls.push(args);
      assert.equal(binary, options.binary);
      assert.equal(config.timeout, 60_000);
      assert.equal(config.maxBuffer, 256 * 1024);
      assert.equal(config.shell, false);
      assert.equal(config.windowsHide, true);
      assert.equal(args[0], 'evidence');
      assert(args.includes('--json'));
      if (args[1] !== 'inspect') {
        assert.equal(args[args.indexOf('--redaction') + 1], 'strict');
        assert.equal(args[args.indexOf('--from') + 1], options.reportDirectory);
      }
      return response(args[1]);
    });
    assert.equal(result.status, 'verified');
    assert(isAbsolute(result.directory));
    assert.equal(calls[1][calls[1].indexOf('--out') + 1], result.directory);
    assert.equal(calls[2][calls[2].indexOf('--from') + 1], result.directory);
    assert.deepEqual(calls.map(args => args[1]), modes);
    paths.push(result.directory);
  }
  assert.notEqual(paths[0], paths[1], 'repeated Action uses cannot reuse stale packages');
});

test('zero failures and a captured comparison are valid package metadata', t => {
  const options = fixture(t, 0);
  writeFileSync(join(options.reportDirectory, 'comparison.json'), '{}');
  const result = packageActionEvidence(options, (_binary, args) => {
    const value = JSON.parse(response(args[1], 0));
    value.manifest.comparison_included = true;
    return JSON.stringify(value);
  });
  assert.equal(result.status, 'verified');
});

test('unavailable reports and invalid opt-in values never start packaging', t => {
  const options = fixture(t);
  let calls = 0;
  const noRun = () => {calls++; throw new Error('Unexpected subprocess');};
  for (const requested of ['TRUE', 'FALSE', 'False', 'yes', 'true\nstatus=verified']) {
    assert.deepEqual(packageActionEvidence({...options, requested}, noRun),
      {status: 'unavailable'});
  }
  assert.deepEqual(packageActionEvidence({...options, telemetryStatus: 'unavailable'},
    noRun), {status: 'unavailable'});
  assert.equal(calls, 0);
});

test('captured run outputs anchor the package even if the report directory is replaced', t => {
  const options = fixture(t);
  for (const changed of [{runID: 'b'.repeat(32)}, {failures: '0'}]) {
    assert.deepEqual(packageActionEvidence({...options, ...changed}, (_binary, args) =>
      response(args[1])), {status: 'unavailable'});
  }
  for (const changed of [{runID: undefined}, {runID: '0'.repeat(32)},
    {failures: 'unknown'}, {failures: '0\npackage_status=verified'}]) {
    let calls = 0;
    assert.deepEqual(packageActionEvidence({...options, ...changed}, () => {calls++; throw new Error('Unexpected process');}),
      {status: 'unavailable'});
    assert.equal(calls, 0);
  }
});

test('unsupported binaries, failed stages and bounded-output errors cannot publish a path', async t => {
  for (const stage of modes) await t.test(stage, t => {
    const options = fixture(t);
    const calls = [];
    const result = packageActionEvidence(options, (_binary, args) => {
      calls.push(args[1]);
      if (args[1] === stage) throw new Error('unsupported command, timeout or maxBuffer: SECRET');
      return response(args[1]);
    });
    assert.deepEqual(result, {status: 'unavailable'});
    assert.deepEqual(calls, modes.slice(0, modes.indexOf(stage) + 1));
  });
});

test('wrong mode, run, counts, policy, coverage and verification fail closed', async t => {
  const changes = [
    value => {value.mode = 'pack';},
    value => {value.manifest.format = 'future';},
    value => {value.manifest.run_id = 'b'.repeat(32);},
    value => {value.manifest.listed_failures = null;},
    value => {value.manifest.exported_traces = 0;},
    value => {value.manifest.trace_redaction = 'best_effort';},
    value => {value.manifest.metadata_redaction = 'verified';},
    value => {value.manifest.coverage = 'complete';},
    value => {value.manifest.run_membership = 'restored';},
    value => {value.manifest.test_results = 'passed';},
    value => {value.manifest.comparison_included = true;},
    value => {value.integrity_verified = true;},
    value => {value.privacy_verified = true;},
  ];
  for (const [index, change] of changes.entries()) await t.test(String(index), t => {
    const options = fixture(t);
    let calls = 0;
    const result = packageActionEvidence(options, () => {
      calls++;
      const value = JSON.parse(response('preview'));
      change(value);
      return JSON.stringify(value);
    });
    assert.deepEqual(result, {status: 'unavailable'});
    assert.equal(calls, 1);
  });
  for (const output of ['not JSON', 'null', '{}']) {
    assert.deepEqual(packageActionEvidence(fixture(t), () => output), {status: 'unavailable'});
  }
  assert.deepEqual(packageActionEvidence(fixture(t), (_binary, args) =>
    response(args[1], 1, {integrity_verified: false})), {status: 'unavailable'});
});

test('entrypoint warns generically without echoing errors and exits successfully', t => {
  const options = fixture(t);
  const output = join(options.tempDirectory, 'outputs');
  const summary = join(options.tempDirectory, 'summary');
  const process = spawnSync(globalThis.process.execPath,
    [fileURLToPath(new URL('./action-evidence.mjs', import.meta.url))], {
      encoding: 'utf8', env: {...globalThis.process.env, PACKAGE_EVIDENCE: 'true',
        GEKO: join(options.tempDirectory, 'SECRET-does-not-exist'), REPORT: options.reportDirectory,
        RUNNER_TEMP: options.tempDirectory, GITHUB_OUTPUT: output, GITHUB_STEP_SUMMARY: summary,
        TELEMETRY_STATUS: options.telemetryStatus, RUN_ID: options.runID, FAILURES: options.failures},
    });
  assert.equal(process.status, 0, process.stderr);
  assert.match(process.stdout, /::warning::/);
  assert(!process.stdout.includes('SECRET'));
  assert.equal(process.stderr, '');
  assert.equal(readFileSync(output, 'utf8'), 'package_status=unavailable\npackage_directory=\n');
  assert.match(readFileSync(summary, 'utf8'), /no raw-report fallback/i);
});

test('Action upload gates exclude raw fallback and preserve the final child status', () => {
  const action = readFileSync(new URL('../action.yml', import.meta.url), 'utf8');
  const steps = action.split(/^    - name: /m);
  const raw = steps.find(step => step.startsWith('Attach run evidence\n'));
  const packaged = steps.find(step => step.startsWith('Attach verified evidence package\n'));
  assert.match(raw, /if: steps\.evidence\.outputs\.package_status == 'not_requested' && steps\.run\.outputs\.telemetry_status == 'available'/);
  assert.match(packaged ?? '', /if: steps\.evidence\.outputs\.package_status == 'verified'/);
  assert.match(packaged, /path: \$\{\{ steps\.evidence\.outputs\.package_directory \}\}/);
  assert(!packaged.includes('geko-report/'), 'verified upload cannot fall back to source artifacts');
  assert.match(action, /package-evidence:\s+description:[^\n]+\n\s+default: "false"/);
  assert.match(action, /Keep the command's exit status[\s\S]*run: exit \$\{\{ steps\.run\.outputs\.status \}\}/);
});

test('CI verifies the package after a nonzero child and checks the Action failure outcome', () => {
  const workflow = readFileSync(new URL('../.github/workflows/ci.yml', import.meta.url), 'utf8');
  const comparison = workflow.split('      - id: compared\n')[1]?.split('\n  sdk-examples:')[0];
  const blocks = (comparison ?? '').split(/^      - name: /m);
  const action = blocks[0];
  const checker = blocks.find(step => step.startsWith('Check failed command, comparison and verified package\n'));
  assert.match(action, /continue-on-error: true/);
  assert.match(action, /run: \.\/bin\/service-map && exit 7/);
  assert.doesNotMatch(action, /^\s+if:/m, 'the intentional failure must run');
  assert.doesNotMatch(checker ?? '', /^\s+(?:continue-on-error|if):/m, 'the verification step cannot be advisory or skipped');
  assert.match(checker, /EXIT_CODE: \$\{\{ steps\.compared\.outputs\.exit-code \}\}/);
  assert.match(checker, /PACKAGE_STATUS: \$\{\{ steps\.compared\.outputs\.package-status \}\}/);
  assert.match(checker, /COMPARISON_STATUS: \$\{\{ steps\.compared\.outputs\.comparison-status \}\}/);
  assert.match(checker, /test "\$COMPARISON_STATUS" = partial/);
  assert.match(checker, /test "\$EXIT_CODE" = 7/);
  assert.match(checker, /ACTION_OUTCOME: \$\{\{ steps\.compared\.outcome \}\}/);
  assert.match(checker, /test "\$ACTION_OUTCOME" = failure/);
  assert.match(checker, /test "\$PACKAGE_STATUS" = verified/);
});
