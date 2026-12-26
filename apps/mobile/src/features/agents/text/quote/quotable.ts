import type { Block, ListItem } from '../markdown/blocks';
import { parseInline, plainTextOf } from '../markdown/inline';
import { parseBlocks } from '../markdown/parse-blocks';

export type Quotable = {
  readonly key: string;
  readonly source: string;
  readonly shown: string;
};

const withoutMarks = (text: string) => plainTextOf(parseInline(text));

function shownIn(item: ListItem): string {
  const [first] = item.blocks;
  return first?.kind === 'paragraph' ? withoutMarks(first.text) : item.source;
}

function partsOf(block: Block): readonly Quotable[] {
  const { start, source, kind } = block;
  const part = { key: start.toString(), source, shown: source };
  switch (kind) {
    case 'rule':
      return [];
    case 'list':
      return block.items.map((item, index) => ({
        ...part,
        key: `${start.toString()} ${index.toString()}`,
        source: item.source,
        shown: shownIn(item),
      }));
    case 'paragraph':
    case 'heading':
      return [{ ...part, shown: withoutMarks(block.text) }];
    case 'code':
      return [{ ...part, shown: block.text }];
    case 'quote':
    case 'table':
      return [part];
  }
}

export const quotablePartsOf = (answer: string): readonly Quotable[] =>
  parseBlocks(answer).flatMap(partsOf);

export function asQuote(text: string): string {
  const lines = text.trim().split('\n');
  return `${lines.map((line) => (line.trim() === '' ? '>' : `> ${line}`)).join('\n')}\n\n`;
}
