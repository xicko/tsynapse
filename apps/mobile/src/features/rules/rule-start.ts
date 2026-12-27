import { t } from '@lingui/core/macro';
import { Workflow } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

import type { RuleDraft } from './rule-draft';

export type RuleStart = Partial<
  Pick<RuleDraft, 'trigger' | 'deviceId' | 'app' | 'words' | 'problem' | 'endedJob' | 'tag'>
>;

const mostWords = 4;
const plainWord = /^\p{L}[\p{L}\p{M}'’-]*$/u;
const around = /^[^\p{L}\p{N}]+|[^\p{L}\p{M}\p{N}]+$/gu;
const endsAPart = /[.,:;!?…]$/u;
const tooShortForAnEnd = 2;

const isShort = (word: string) => word.length <= tooShortForAnEnd;

function withoutShortEnds(words: readonly string[]): readonly string[] {
  const first = words.findIndex((word) => !isShort(word));
  const last = words.findLastIndex((word) => !isShort(word));
  return first < 0 ? [] : words.slice(first, last + 1);
}

export function fewWordsOf(title: string): string {
  const words: string[] = [];
  for (const written of title.split(/\s+/u)) {
    const word = written.replace(around, '');
    const isPlain = plainWord.test(word);
    if (isPlain) words.push(word);
    const isOver = isPlain
      ? endsAPart.test(written) || words.length === mostWords
      : words.length > 0;
    if (isOver) break;
  }
  return withoutShortEnds(words).join(' ');
}

export function makeRuleFrom(start: RuleStart): void {
  void openSheet('rule-sheet', { start });
}

export const ruleItem = (start: RuleStart): MenuItem => ({
  name: 'rule',
  label: t`Make a rule`,
  icon: Workflow,
  run: () => makeRuleFrom(start),
});
