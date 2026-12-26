import { isOpenable } from '../text/markdown/link-targets';

const onItsComputer =
  /^http:\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])(?::\d{1,5})?(?:[/?#]|$)/i;
const usualPort = '80';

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
