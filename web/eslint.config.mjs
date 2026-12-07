// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import nextConfig from 'eslint-config-next';

const config = [
  ...nextConfig,
  {
    rules: {
      // Non-negotiable (project rule): never inject raw HTML.
      'react/no-danger': 'error',
    },
  },
  {
    ignores: ['.next/**', 'out/**', 'node_modules/**'],
  },
];

export default config;
