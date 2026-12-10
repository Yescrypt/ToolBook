// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

// Seeds a tool with 105 commands so pagination (100 per page) has a page 2.
const BASE = `http://127.0.0.1:${process.env.TOOLBOOK_E2E_PORT ?? '7799'}/api/v1`;

export default async function globalSetup(): Promise<void> {
  const { csrf } = (await (await fetch(`${BASE}/session`)).json()) as { csrf: string };
  const post = async (path: string, body: unknown) => {
    const res = await fetch(`${BASE}${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-ToolBook-CSRF': csrf },
      body: JSON.stringify(body),
    });
    if (!res.ok && res.status !== 409) throw new Error(`POST ${path} -> ${res.status} ${await res.text()}`);
    return res.status;
  };
  // 409 on re-runs with a reused server: tool already seeded.
  const created = await post('/tools', {
    slug: 'e2e-pagination',
    name: 'E2E Pagination',
    section: 'basic',
    description: { en: 'test tool for pagination E2E' },
    os: ['linux'],
  });
  if (created === 409) return;
  await post('/tools/e2e-pagination/categories', { slug: 'cat', order: 1, name: { en: 'Cat' } });
  for (let start = 1; start <= 105; start += 10) {
    await Promise.all(
      Array.from({ length: Math.min(10, 106 - start) }, (_, i) =>
        post('/tools/e2e-pagination/commands', {
          category: 'cat',
          title: { en: `cmd ${start + i}` },
          command: `echo ${start + i}`,
          explanation: { en: { summary: 'prints a number' } },
          risk: 'passive',
        }),
      ),
    );
  }
}
