import { revealHidden } from './plain-text';

const namedAtFirst = 5;

export function joined(parts: readonly string[]): string {
  return parts.length < 2
    ? parts.join('')
    : `${parts.slice(0, -1).join(', ')} and ${parts.at(-1) ?? ''}`;
}

export function namedFirst(names: readonly string[], count: number): string {
  const shown = names.slice(0, namedAtFirst).map(revealHidden);
  const more = count - shown.length;
  return joined(more > 0 ? [...shown, `${more.toLocaleString('en')} more`] : shown);
}
