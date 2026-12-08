const config = {
  title: 'Geko Docs',
  tagline: 'Find the failure. Follow the trace.',
  url: process.env.DEPLOY_PRIME_URL || process.env.URL || 'https://geko-docs.netlify.app',
  baseUrl: '/',
  trailingSlash: true,
  favicon: 'img/geko.svg',
  organizationName: 'YunusEmreAlps',
  projectName: 'geko',
  onBrokenLinks: 'throw',
  onBrokenAnchors: 'throw',
  markdown: {hooks: {onBrokenMarkdownLinks: 'throw'}},
  noIndex: Boolean(process.env.CONTEXT && process.env.CONTEXT !== 'production'),
  i18n: {
    defaultLocale: 'en',
    locales: ['en', 'tr'],
    localeConfigs: {
      en: {label: 'English', htmlLang: 'en'},
      tr: {label: 'Türkçe', htmlLang: 'tr'},
    },
  },
  presets: [['classic', {
    docs: {
      path: '../docs',
      routeBasePath: '/',
      include: ['README.md', 'getting-started.md', 'connect.md', 'investigate.md',
        'configuration.md', 'server.md', 'agents.md', 'evidence.md',
        'collector-doctor.md', 'telemetry-budget.md', 'otel-compatibility.md',
        'agent-walkthrough.md'],
      sidebarPath: './sidebars.js',
      editLocalizedFiles: true,
      editUrl: ({locale, docPath}) =>
        `https://github.com/YunusEmreAlps/geko/edit/master/${locale === 'en'
          ? 'docs'
          : `website/i18n/${locale}/docusaurus-plugin-content-docs/current`}/${docPath}`,
    },
    blog: false,
    pages: false,
    theme: {customCss: './src/css/custom.css'},
  }]],
  themeConfig: {
    colorMode: {respectPrefersColorScheme: true},
    announcementBar: {
      id: 'development-documentation',
      // The small theme content component translates this notice with Translate.
      content: 'Development documentation',
      isCloseable: false,
    },
    navbar: {
      title: 'Geko',
      logo: {alt: 'Geko climber', src: 'img/geko.svg', width: 30, height: 30},
      items: [
        {to: '/getting-started/', label: 'Get started', position: 'left'},
        {to: '/connect/', label: 'Connect', position: 'left'},
        {type: 'localeDropdown', position: 'right'},
        {href: 'https://github.com/YunusEmreAlps/geko', label: 'GitHub', position: 'right'},
      ],
    },
    footer: {
      style: 'dark',
      links: [{title: 'Geko', items: [
        {label: 'Source and issues', href: 'https://github.com/YunusEmreAlps/geko'},
        {label: 'Releases', href: 'https://github.com/YunusEmreAlps/geko/releases'},
        {label: 'MIT license', href: 'https://github.com/YunusEmreAlps/geko/blob/master/LICENSE'},
      ]}],
      copyright: 'Geko · OpenTelemetry trace investigation',
    },
    prism: {additionalLanguages: ['go', 'powershell', 'toml', 'sql', 'java', 'csharp']},
  },
};

export default config;
