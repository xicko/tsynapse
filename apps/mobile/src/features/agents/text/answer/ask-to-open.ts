import { openWhenAgreed } from '@/components/open-link';

import { hostOf, isOpenable } from '../markdown/link-targets';

export async function askToOpen(target: string): Promise<void> {
  if (isOpenable(target)) await openWhenAgreed(target, hostOf(target));
}
