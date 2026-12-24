import { createReadStream, existsSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join } from 'node:path';

const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css' };
const nothing = { items: [], kinds: [], alertsEnabled: true, wakeEnabled: true };

export async function serveExport(root, answers = {}) {
  const server = createServer(({ url }, response) => {
    const { pathname } = new URL(url, 'http://hub.test');
    if (pathname.startsWith('/api/')) {
      response.setHeader('Content-Type', 'application/json');
      response.end(JSON.stringify(answers[pathname.replace('/api/v1', '')] ?? nothing));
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
