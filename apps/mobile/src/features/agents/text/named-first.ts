import { firstInAList } from '@/sentences/in-a-list';

import { revealHidden } from './plain-text';

const namedAtFirst = 5;

export function namedFirst(names: readonly string[], count: number): string {
  return firstInAList(names.map(revealHidden), namedAtFirst, count);
}
