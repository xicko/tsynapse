import { createReadStream, existsSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join } from 'node:path';

const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css' };
const nothing = { items: [], kinds: [], alertsEnabled: true, wakeEnabled: true };

export async function serveExport(root, answers = {}) {
  if (!existsSync(join(root, 'index.html'))) {
    console.error(
      `did not run: there is no web export in ${root}, make it with pnpm --filter @tsynapse/mobile build`,
    );
    process.exit(1);
  }
  const server = createServer(({ url }, response) => {
    const { pathname, searchParams } = new URL(url, 'http://hub.test');
    if (pathname.startsWith('/api/')) {
      const answer = answers[pathname.replace('/api/v1', '')] ?? nothing;
      response.setHeader('Content-Type', 'application/json');
      response.end(JSON.stringify(typeof answer === 'function' ? answer(searchParams) : answer));
      return;
    }
    const asked = join(root, pathname);
    const file = existsSync(asked) && statSync(asked).isFile() ? asked : join(root, 'index.html');
    response.setHeader('Content-Type', types[extname(file)] ?? 'application/octet-stream');
    createReadStream(file).pipe(response);
  });
  await new Promise((ready) => server.listen(0, '127.0.0.1', ready));
  return {
    origin: `http://127.0.0.1:${server.address().port}`,
    close: () => server.close(),
  };
}
