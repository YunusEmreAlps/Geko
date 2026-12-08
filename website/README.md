# Geko documentation site

Public documentation: [geko-docs.netlify.app](https://geko-docs.netlify.app/).
Coding agents and test runs: [agents guide](https://geko-docs.netlify.app/agents/).

This private package renders the public allowlist in `docusaurus.config.js`
directly from `../docs`. The sibling `Geko Docs` folder is not used. Shared guides
remain plain Markdown; no generated content copies or custom transformation
pipeline are maintained.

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
site; `npm run check` rebuilds first. Tests check the sitemap allowlist, local
references, development labels and representative shared Markdown rendering.
The Go application and its release archives do not need this Node package.

The pinned overrides in `package.json` patch inherited worker-pool, serializer
and development-server dependencies. Review them when upgrading Docusaurus;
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
v0.2.0 documentation baseline without claiming it is the latest release.
Keep source-only availability notes next to affected commands. Update this
policy deliberately when released documentation becomes the default.

## Editing

- Edit user content only in `../docs`; add its filename to both the allowlist
  and sidebar when publishing a new page. Update sitemap acceptance routes.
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

No blog, analytics, custom search service, translations or historical version
copies are enabled in this first implementation.
