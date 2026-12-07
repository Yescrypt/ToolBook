// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

const isDev = process.env.NODE_ENV === 'development';

/** @type {import('next').NextConfig} */
const nextConfig = {
  // output: 'export' and rewrites() are mutually exclusive in `next build`,
  // so output is only set for the production export build; `next dev`
  // leaves it unset and uses the proxy rewrite instead (SPEC §16.1).
  ...(isDev ? {} : { output: 'export' }),
  images: { unoptimized: true },
  trailingSlash: true,
  ...(isDev
    ? {
        async rewrites() {
          return [{ source: '/api/:path*', destination: 'http://127.0.0.1:7777/api/:path*' }];
        },
      }
    : {}),
};

export default nextConfig;
