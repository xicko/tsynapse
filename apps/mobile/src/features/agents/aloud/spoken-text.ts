import type { Block, ListItem } from '../text/markdown/blocks';
import { parseInline, plainTextOf, type Span } from '../text/markdown/inline';
import { hostOf } from '../text/markdown/link-targets';

type Words = { readonly code: string; readonly table: string };

const english: Words = { code: 'code', table: 'table' };
const spoken: Readonly<Record<string, Words>> = {
  en: english,
  mn: { code: 'код', table: 'хүснэгт' },
};

const longestPiece = 400;
const longestCode = 40;
const unspoken = /[\p{So}\uFE0F\u200D]/gu;
const spaces = /\s+/g;
const endOfSentence = /[.!?…:;]\s|[。！？]/g;

type Say = (span: Extract<Span, { readonly text: string }>) => string;

function wordsOf(spans: readonly Span[], say: Say): string {
  return spans
    .map((span) => {
      if (!('spans' in span)) return say(span);
      if (span.kind === 'link' && plainTextOf(span.spans) === span.target) {
        return hostOf(span.target) ?? '';
      }
      return wordsOf(span.spans, say);
    })
    .join('');
}

const tidy = (text: string) => text.replace(unspoken, ' ').replace(spaces, ' ').trim();

type Speaker = { readonly say: Say; readonly code: string; readonly table: string };

function linesOfItem({ blocks }: ListItem, number: number | undefined, speaker: Speaker) {
  const [first = '', ...rest] = blocks.flatMap((block) => linesOf(block, speaker));
  return [number === undefined ? first : `${number}. ${first}`, ...rest];
}

function linesOf(block: Block, speaker: Speaker): readonly string[] {
  switch (block.kind) {
    case 'paragraph':
    case 'heading':
      return [wordsOf(parseInline(block.text), speaker.say)];
    case 'code':
      return [speaker.code];
    case 'table':
      return [speaker.table];
    case 'quote':
      return block.blocks.flatMap((inner) => linesOf(inner, speaker));
    case 'list':
      return block.items.flatMap((item, index) =>
        linesOfItem(item, block.first === undefined ? undefined : block.first + index, speaker),
      );
    case 'rule':
      return [];
  }
}

function endWithin(text: string): number {
  const start = text.slice(0, longestPiece);
  const sentence = [...start.matchAll(endOfSentence)].at(-1);
  if (sentence) return sentence.index + sentence[0].length;
  const space = start.lastIndexOf(' ');
  if (space > 0) return space;
  const isInsideACharacter = /[\uD800-\uDBFF]$/.test(start);
  return isInsideACharacter ? longestPiece - 1 : longestPiece;
}

function piecesOf(line: string): readonly string[] {
  const pieces: string[] = [];
  let rest = line;
  while (rest.length > longestPiece) {
    const end = endWithin(rest);
    pieces.push(rest.slice(0, end).trim());
    rest = rest.slice(end).trim();
  }
  return [...pieces, rest].filter((piece) => /[\p{L}\p{N}]/u.test(piece));
}

export function proseOf(blocks: readonly Block[]): string {
  const say: Say = ({ kind, text }) => (kind === 'code' ? ' ' : text);
  return tidy(blocks.flatMap((block) => linesOf(block, { say, code: '', table: '' })).join('\n'));
}

export function spokenPieces(blocks: readonly Block[], language: string): readonly string[] {
  const { code, table } = spoken[language] ?? english;
  const say: Say = ({ kind, text }) => (kind === 'code' && text.length > longestCode ? code : text);
  return blocks
    .flatMap((block) => linesOf(block, { say, code, table }))
    .flatMap((line) => piecesOf(tidy(line)));
}
