import assert from 'node:assert/strict';
import {readFile, stat} from 'node:fs/promises';
import {resolve, join} from 'node:path';
import test from 'node:test';

const build = resolve(import.meta.dirname, '../build');
const routes = ['/', '/getting-started/', '/connect/', '/investigate/', '/configuration/',
  '/server/', '/agents/', '/evidence/', '/collector-doctor/', '/telemetry-budget/',
  '/otel-compatibility/', '/agent-walkthrough/'];

test('sitemap contains only the explicitly published guides', async () => {
  const sitemap = await readFile(join(build, 'sitemap.xml'), 'utf8');
  const actual = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => new URL(match[1]).pathname);
  assert.deepEqual(actual.sort(), [...routes].sort());
});

test('engineering records are not emitted as public routes or copied data', async () => {
  for (const path of ['roadmap/index.html', 'competitive-research/index.html',
    'design-review-2026-11-24/index.html', 'benchmarks']) {
    await assert.rejects(stat(join(build, path)), {code: 'ENOENT'});
  }
});

test('published guides disclose development scope and have working local references', async () => {
  for (const route of routes) {
    const html = await readFile(join(build, route, 'index.html'), 'utf8');
    assert(html.includes('Development documentation'), `${route}: development banner`);
    assert(html.includes('v0.2.0'), `${route}: released baseline link`);
    for (const match of html.matchAll(/(?:href|src)="([^"\s]+)"/g)) {
      const value = match[1].replaceAll('&amp;', '&');
      if (/^(?:https?:|mailto:|data:|javascript:|\/\/)/.test(value)) continue;
      const url = new URL(value, `https://docs.example.test${route}`);
      const path = decodeURIComponent(url.pathname);
      let target = join(build, path);
      if ((await stat(target)).isDirectory()) target = join(target, 'index.html');
      await stat(target);
      if (url.hash && target.endsWith('.html')) {
        const content = await readFile(target, 'utf8');
        const id = decodeURIComponent(url.hash.slice(1));
        assert(content.includes(`id="${id}"`), `${route}: missing target ${value}`);
      }
    }
  }
});

test('shared Markdown retains native disclosure and source-only evidence labels', async () => {
  const investigation = await readFile(join(build, 'investigate/index.html'), 'utf8');
  assert.match(investigation, /<details(?:\s|>)/, 'native details blocks render');
  const evidence = await readFile(join(build, 'evidence/index.html'), 'utf8');
  assert(evidence.includes('Unreleased source feature'), 'evidence availability is local as well as global');
  assert(evidence.includes('geko evidence inspect'), 'code examples render');
  assert(!evidence.includes('href="../README.md'), 'repository paths do not leak into site routes');
});
