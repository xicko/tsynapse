import { openWhenAgreed } from '@/components/open-link';

import { linkTarget } from '../emulator/link-target';

export async function askToOpen(text: string): Promise<void> {
  const target = linkTarget(text);
  if (target !== undefined) await openWhenAgreed(target, new URL(target).host);
}
