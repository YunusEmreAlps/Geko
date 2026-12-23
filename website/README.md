# Geko documentation site

Public documentation: [geko-docs.netlify.app](https://geko-docs.netlify.app/).
Coding agents and test runs: [agents guide](https://geko-docs.netlify.app/agents/).

This private package renders the public allowlist in `docusaurus.config.js`
directly from `../docs`. The sibling `Geko Docs` folder is not used. Shared guides
remain plain Markdown. Turkish translations live in Docusaurus's native
`i18n/tr` directory; no custom transformation pipeline is maintained.

## Local development

Use Node from `.nvmrc` (22.21.1) and npm 10. From this repository's root:

```sh
cd website
npm ci
npm start
```

For the production output and acceptance checks:

```sh
npm run check
npm run serve -- --host 127.0.0.1
```

Open the local URL printed by Docusaurus. `npm test` checks an already built
site; `npm run check` rebuilds both languages first. Tests check each locale's
sitemap allowlist, local references, development labels, language metadata,
edit links and executable examples in the translations.
The Go application and its release archives do not need this Node package.

English is the default at `/`; Turkish is available at `/tr/`. The language
selector keeps the current guide. The development server serves one language
at a time: use `npm start -- --locale tr` for Turkish. To test switching between
languages, use the full production build and `npm run serve`.

The pinned overrides in `package.json` patch inherited worker-pool, serializer,
HTML/CSS parser and development-server dependencies. The parser overrides break
`cheerio`, which Docusaurus uses only for blog feeds, so keep `blog: false`
until `cheerio` supports `domutils` 4. Review them when upgrading Docusaurus;
remove an override only when upstream resolves to a fixed version. Run
`npm audit` and the clean build/render checks after dependency changes.

## Publishing on Netlify

Connect the **Geko repository**, using the root `netlify.toml`:

| Setting | Value |
| --- | --- |
| Base | Repository root |
| Command | `cd website && npm ci && npm run build` |
| Publish | `website/build` |
| Node | `22.21.1` |

The config uses Netlify's deploy URL (`DEPLOY_PRIME_URL` or `URL`), falling back
to the canonical `https://geko-docs.netlify.app` origin. Local development still
uses the localhost URL printed by Docusaurus. For another host, set `URL`
explicitly to the public site origin. Preview/branch builds are marked noindex. The repo-root
base keeps shared guide and asset changes within the build's input scope.
No Go server, SQLite file, access token or API secret is needed by this site.

All pages are development documentation. The non-dismissible banner links the
v0.3.0 documentation baseline without claiming it is the latest release.
Keep source-only availability notes next to affected commands. Update this
policy deliberately when released documentation becomes the default.

## Editing

- Edit the English source in `../docs`; add its filename to both the allowlist
  and sidebar when publishing a new page. Update sitemap acceptance routes and
  provide its Turkish translation before publication.
- Keep links between published guides relative (`connect.md`). Point examples,
  repository files and excluded records to intentional GitHub URLs.
- Keep Markdown usable on GitHub: ordinary links, fenced examples, native
  `<details>` and portable blockquote warnings. Avoid JSX in shared guides.
- Reuse the existing climber SVG; if it changes, update `static/img/geko.svg`
  from `../web/assets/geko.svg`.
- Do not publish the engineering ledger, raw benchmark records or review notes
  merely by adding them to the sidebar; the allowlist is the build boundary.
- `docs.yml` is an independent, path-filtered CI workflow. It builds/tests the
  site and fails on high/critical npm advisories without adding npm to the Go
  build or release jobs.

## Translations

All 12 published guides have Turkish versions in
`i18n/tr/docusaurus-plugin-content-docs/current/`. English remains the source
of truth. Review the matching Turkish guide whenever the English guide changes;
Docusaurus otherwise permits English fallback, which can hide missing work.
The acceptance tests reject a missing translation and changed code fences.

- Translate explanations, tables, image descriptions and navigation text.
  Preserve commands, configuration keys, URLs, limits and actual English app
  controls so users can follow the instructions in the application.
- Write Turkish as instructions for a developer, rather than following English
  sentence structure. Prefer short, direct sentences and familiar words such as
  `öznitelik`, `arayüz` and `çalıştırılabilir dosya` in prose. Keep established
  OpenTelemetry terms such as `trace`, `span` and `Collector` consistent; retain
  the original labels when referring to controls in the English application.
- Use explicit English heading IDs (`## Türkçe başlık {#original-heading}`)
  to preserve cross-guide links. Reuse screenshots from `../docs/images` and
  explain that they show the English application UI.
- Localize theme messages in `i18n/tr/code.json`, navbar/footer labels in
  `i18n/tr/docusaurus-theme-classic`, and sidebar labels in
  `i18n/tr/docusaurus-plugin-content-docs/current.json`.
- `npm exec -- docusaurus write-translations --locale tr` updates the theme
  message catalogs; it does not translate guide prose. Review its diff.
- Add a new locale only with reviewed guides, interface messages and acceptance
  routes. The existing path-filtered docs CI also covers translation changes.

No blog, analytics, custom search service or historical version copies are
enabled. The documentation language selector does not change Geko's app UI.
