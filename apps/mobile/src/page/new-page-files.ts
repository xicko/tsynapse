import { ownRelease } from '@/releases/own-release';
import { releaseOfPage } from '@/releases/release-of-page';

const linked = ['stylesheet', 'preload', 'prefetch']
  .map((kind) => `link[rel="${kind}"][href]`)
  .join(', ');

async function read(address: string, options: RequestInit): Promise<Response> {
  const answer = await fetch(address, options);
  if (!answer.ok) throw new Error(`${address}: ${answer.status}`);
  return answer;
}

function filesOf(page: Document): ReadonlySet<string> {
  const scripts = Array.from(page.querySelectorAll('script[src]'), (one) =>
    one.getAttribute('src'),
  );
  const links = Array.from(page.querySelectorAll(linked), (one) => one.getAttribute('href'));
  return new Set([...scripts, ...links].filter((address) => address !== null));
}

async function bring(): Promise<boolean> {
  const start = await read('/', { cache: 'no-cache' });
  const page = new DOMParser().parseFromString(await start.text(), 'text/html');
  const own = ownRelease();
  if (own !== undefined && releaseOfPage(page) === own) return false;
  for (const address of filesOf(page)) {
    const file = await read(address, { priority: 'low' });
    await file.arrayBuffer();
  }
  return true;
}

let coming: Promise<boolean> | undefined;

export function bringNewPage(): Promise<boolean> {
  coming ??= bring().finally(() => {
    coming = undefined;
  });
  return coming;
}
