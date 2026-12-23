import assert from 'node:assert/strict';
import {readFile, stat} from 'node:fs/promises';
import {createRequire} from 'node:module';
import {resolve, join} from 'node:path';
import test from 'node:test';

const build = resolve(import.meta.dirname, '../build');
const englishRoutes = ['/', '/getting-started/', '/connect/', '/investigate/', '/configuration/',
  '/server/', '/agents/', '/evidence/', '/collector-doctor/', '/telemetry-budget/',
  '/otel-compatibility/', '/agent-walkthrough/'];
const routes = [...englishRoutes, ...englishRoutes.map((route) => '/tr' + route)];

test('each locale sitemap contains only the explicitly published guides', async () => {
  for (const prefix of ['', 'tr/']) {
    const sitemap = await readFile(join(build, prefix, 'sitemap.xml'), 'utf8');
    const actual = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => new URL(match[1]).pathname);
    assert.deepEqual(actual.sort(), englishRoutes.map((route) => '/' + prefix + route.slice(1)).sort());
  }
});

test('engineering records are not emitted as public routes or copied data', async () => {
  for (const prefix of ['', 'tr/']) {
    for (const path of ['roadmap/index.html', 'competitive-research/index.html',
      'design-review-2026-11-24/index.html', 'benchmarks']) {
      await assert.rejects(stat(join(build, prefix, path)), {code: 'ENOENT'});
    }
  }
});

test('published guides disclose development scope and have working local references', async () => {
  for (const route of routes) {
    const html = await readFile(join(build, route, 'index.html'), 'utf8');
    assert(html.includes(route.startsWith('/tr/') ? 'Geliştirme dokümantasyonu' : 'Development documentation'), `${route}: localized development banner`);
    assert.match(html, route.startsWith('/tr/') ? /<html[^>]*lang="tr"/ : /<html[^>]*lang="en"/, `${route}: document language`);
    assert(html.includes('v0.3.0'), `${route}: released baseline link`);
    const englishPath = route.startsWith('/tr/') ? route.slice(3) : route;
    const filename = englishPath === '/' ? 'README.md' : englishPath.slice(1, -1) + '.md';
    const editDirectory = route.startsWith('/tr/')
      ? 'website/i18n/tr/docusaurus-plugin-content-docs/current' : 'docs';
    assert(html.includes(`https://github.com/YunusEmreAlps/geko/edit/master/${editDirectory}/${filename}`),
      `${route}: edit link targets the correct language source`);
    const alternatives = [...html.matchAll(/<link\b[^>]*rel="alternate"[^>]*>/g)].map((match) => match[0]);
    for (const [language, path] of [['en', englishPath], ['tr', '/tr' + englishPath]]) {
      assert(alternatives.some((tag) =>
        new RegExp(`hreflang="${language}"`, 'i').test(tag) &&
        new URL(tag.match(/href="([^"]+)"/)[1]).pathname === path),
      `${route}: alternate language ${language} retains the guide path`);
    }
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

test('shared Markdown retains native disclosure and evidence availability labels', async () => {
  const investigation = await readFile(join(build, 'investigate/index.html'), 'utf8');
  assert.match(investigation, /<details(?:\s|>)/, 'native details blocks render');
  const evidence = await readFile(join(build, 'evidence/index.html'), 'utf8');
  assert(evidence.includes('These commands require v0.3.0 or later'), 'evidence availability is local as well as global');
  assert(evidence.includes('geko evidence inspect'), 'code examples render');
  assert(!evidence.includes('href="../README.md'), 'repository paths do not leak into site routes');
});

test('every published guide has a Turkish translation, preserving executable examples', async () => {
  const names = ['README', ...englishRoutes.filter((route) => route !== '/').map((route) => route.slice(1, -1))];
  for (const name of names) {
    const source = await readFile(resolve(import.meta.dirname, '../../docs', name + '.md'), 'utf8');
    const translated = await readFile(resolve(import.meta.dirname, '../i18n/tr/docusaurus-plugin-content-docs/current', name + '.md'), 'utf8');
    assert.notEqual(translated, source, `${name}: translated content rather than fallback`);
    const blocks = (text) => [...text.replaceAll('\r\n', '\n').matchAll(/^```[^\n]*\n([\s\S]*?)^```/gm)].map((match) => match[0]);
    assert.deepEqual(blocks(translated), blocks(source), `${name}: CLI/config examples preserved`);
  }
});

// package.json overrides replace css-select, css-what and domutils with newer
// major versions than these packages declare.
test('packages the build uses still work with the overridden parsers', () => {
  const require = createRequire(import.meta.url);
  const PrettyError = require('pretty-error');
  assert.match(new PrettyError().render(new Error('sample failure')), /sample failure/);
  const {optimize} = require('svgo');
  const {data} = optimize('<svg xmlns="http://www.w3.org/2000/svg"><style>.a>.b{fill:red}</style><g class="a"><path class="b" d="M0 0h1"/></g></svg>');
  assert.match(data, /red/);
});

test('the blog stays off while its cheerio dependency cannot run on the overrides', async () => {
  const config = await readFile(resolve(import.meta.dirname, '../docusaurus.config.js'), 'utf8');
  assert.match(config, /^\s*blog: false,$/m);
});
