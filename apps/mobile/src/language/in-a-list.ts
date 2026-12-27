import { plural, t } from '@lingui/core/macro';

export function inAList(parts: readonly string[]): string {
  const others = parts.slice(0, -1).join(', ');
  const last = parts.at(-1) ?? '';
  return others ? t`${others} and ${last}` : last;
}

export function firstInAList(
  parts: readonly string[],
  most: number,
  count: number = parts.length,
): string {
  const shown = parts.slice(0, most);
  const more = count - shown.length;
  return inAList(more > 0 ? [...shown, plural(more, { one: '# more', other: '# more' })] : shown);
}
