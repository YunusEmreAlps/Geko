import {execFileSync} from 'node:child_process';
import {appendFileSync, existsSync, mkdtempSync} from 'node:fs';
import {join, resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {validRunID} from './action-report.mjs';

// The CLI owns file/path/size checks and redaction. This adapter only checks
// that every stage belongs to this Action run and preserves its guarantees.
export function packageActionEvidence({requested, binary, reportDirectory, tempDirectory,
  telemetryStatus, runID, failures: capturedFailures}, run = execFileSync) {
  if (!requested || requested === 'false') return {status: 'not_requested'};
  try {
    if (requested !== 'true' || [binary, reportDirectory, tempDirectory].some(value =>
      typeof value !== 'string' || !value || /[\r\n]/.test(value))) throw new Error('Invalid inputs');
    if (telemetryStatus !== 'available' || !validRunID(runID) || typeof capturedFailures !== 'string' ||
        !/^(0|[1-9]\d*)\+?$/.test(capturedFailures)) throw new Error('Unavailable run outputs');
    const failures = Number(capturedFailures.replace('+', ''));
    if (!Number.isSafeInteger(failures)) throw new Error('Invalid count');
    const comparison = existsSync(join(reportDirectory, 'comparison.json'));
    const directory = join(mkdtempSync(join(resolve(tempDirectory), 'geko-evidence-')), 'package');
    for (const mode of ['preview', 'pack', 'inspect']) {
      const args = ['evidence', mode, '--from', mode === 'inspect' ? directory : reportDirectory, '--json'];
      if (mode !== 'inspect') args.push('--redaction', 'strict');
      if (mode === 'pack') args.push('--out', directory);
      const result = JSON.parse(run(binary, args, {encoding: 'utf8', timeout: 60_000,
        maxBuffer: 256 * 1024, shell: false, windowsHide: true, stdio: ['ignore', 'pipe', 'pipe']}));
      const manifest = result?.manifest;
      if (result?.mode !== mode || result.integrity_verified !== (mode === 'inspect') ||
          result.privacy_verified !== false || manifest?.format !== 'geko.evidence/v1' ||
          manifest.run_id !== runID || manifest.report_status !== 'available' ||
          manifest.listed_failures !== failures || manifest.exported_traces !== failures ||
          manifest.trace_redaction !== 'strict' || manifest.metadata_redaction !== 'as_captured' ||
          manifest.coverage !== 'retained_only' || manifest.run_membership !== 'report_declared' ||
          manifest.test_results !== 'not_included' || manifest.comparison_included !== comparison) {
        throw new Error('Inconsistent evidence result');
      }
    }
    return {status: 'verified', directory};
  } catch {
    // Child output and filesystem errors can contain telemetry or credentials.
    // Never include them in annotations, summaries or Action outputs.
    return {status: 'unavailable'};
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const result = packageActionEvidence({requested: process.env.PACKAGE_EVIDENCE,
    binary: process.env.GEKO, reportDirectory: process.env.REPORT, tempDirectory: process.env.RUNNER_TEMP,
    telemetryStatus: process.env.TELEMETRY_STATUS, runID: process.env.RUN_ID, failures: process.env.FAILURES});
  appendFileSync(process.env.GITHUB_OUTPUT, `package_status=${result.status}\npackage_directory=${result.directory ?? ''}\n`);
  if (result.status === 'verified') {
    appendFileSync(process.env.GITHUB_STEP_SUMMARY, '\n### Geko evidence package\n\nLocal integrity verified; trace redaction: strict. Privacy is not verified. Review captured metadata before sharing. This does not prove complete telemetry or a fix.\n');
  } else if (result.status === 'unavailable') {
    process.stdout.write('::warning::Geko evidence package unavailable; no raw-report fallback. The test command status is unchanged.\n');
    appendFileSync(process.env.GITHUB_STEP_SUMMARY, '\n### Geko evidence package unavailable\n\nNo raw-report fallback. Use a compatible binary and check the completed run report. The test command status is unchanged.\n');
  }
}
