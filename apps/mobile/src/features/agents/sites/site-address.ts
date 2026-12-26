import { isOpenable } from '../text/markdown/link-targets';

const onItsComputer =
  /^http:\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])(?::\d{1,5})?(?:[/?#]|$)/i;
const usualPort = '80';
const longestText = 600;
const dot = String.raw`[.\u3002\uff0e\uff61]`;
const part = String.raw`[\p{L}\p{N}_-]+`;
const places = [
  'localhost',
  String.raw`\[[\da-f:.]+\]`,
  String.raw`\d{1,3}(?:\.\d{1,3}){3}`,
  String.raw`${part}(?:${dot}${part})*${dot}\p{L}[\p{L}\p{N}-]+`,
];
const named = new RegExp(
  String.raw`(?:[a-z][a-z\d+.-]*:\/\/)?(?:${places.join('|')})(?::\d{1,5})?(?![\p{L}\p{N}])`,
  'giu',
);

export type SiteAddress = { readonly port: number; readonly path: string };

export function siteAt(address: string): SiteAddress | undefined {
  if (!onItsComputer.test(address) || !isOpenable(address)) return undefined;
  try {
    const { port, pathname, search, hash } = new URL(address);
    return { port: Number(port || usualPort), path: `${pathname}${search}${hash}` };
  } catch {
    return undefined;
  }
}

export function namesAnother(text: string, { port }: SiteAddress): boolean {
  if (text.length > longestText) return true;
  return [...text.matchAll(named)].some(([address]) => {
    const written = address.includes('://') ? address : `http://${address}`;
    return siteAt(written)?.port !== port;
  });
}
