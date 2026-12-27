import { revealHidden } from '@/components/plain-text';
import { firstInAList } from '@/sentences/in-a-list';

const namedAtFirst = 5;

export function namedFirst(names: readonly string[], count: number): string {
  return firstInAList(names.map(revealHidden), namedAtFirst, count);
}
