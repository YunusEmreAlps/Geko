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
  i18n: {defaultLocale: 'en', locales: ['en']},
  presets: [['classic', {
    docs: {
      path: '../docs',
      routeBasePath: '/',
      include: ['README.md', 'getting-started.md', 'connect.md', 'investigate.md',
        'configuration.md', 'server.md', 'agents.md', 'evidence.md',
        'collector-doctor.md', 'telemetry-budget.md', 'otel-compatibility.md',
        'agent-walkthrough.md'],
      sidebarPath: './sidebars.js',
      editUrl: 'https://github.com/YunusEmreAlps/geko/edit/master/docs/',
    },
    blog: false,
    pages: false,
    theme: {customCss: './src/css/custom.css'},
  }]],
  themeConfig: {
    colorMode: {respectPrefersColorScheme: true},
    announcementBar: {
      id: 'development-documentation',
      content: 'Development documentation — features may differ from released binaries. Check <code>geko version</code>. <a href="https://github.com/YunusEmreAlps/geko/tree/v0.2.0/docs">v0.2.0 documentation baseline</a>.',
      isCloseable: false,
    },
    navbar: {
      title: 'Geko',
      logo: {alt: 'Geko climber', src: 'img/geko.svg', width: 30, height: 30},
      items: [
        {to: '/getting-started/', label: 'Get started', position: 'left'},
        {to: '/connect/', label: 'Connect', position: 'left'},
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
