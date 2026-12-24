import type { AgentEvent } from '@tsynapse/api';

import type { Block } from './markdown/blocks';
import { parseBlocks } from './markdown/parse-blocks';

export type AnswerPart = {
  readonly blocks: readonly Block[];
  readonly copies: string | undefined;
};

const partLength = 3_000;
const shortAnswer = 200;
const known = new WeakMap<AgentEvent, readonly AnswerPart[]>();

export function deservesCopying(blocks: readonly Block[]): boolean {
  const [first] = blocks;
  return blocks.length > 1 || (first !== undefined && first.source.length > shortAnswer);
}

function split(text: string): readonly AnswerPart[] {
  const blocks = parseBlocks(text);
  const parts: Block[][] = [[]];
  let length = 0;
  for (const block of blocks) {
    if (length > 0 && length + block.source.length > partLength) {
      parts.push([]);
      length = 0;
    }
    parts.at(-1)?.push(block);
    length += block.source.length;
  }
  const copies = deservesCopying(blocks) ? text : undefined;
  return parts.map((part, index) => ({
    blocks: part,
    copies: index === parts.length - 1 ? copies : undefined,
  }));
}

export function answerParts(event: AgentEvent): readonly AnswerPart[] {
  const before = known.get(event);
  if (before) return before;
  const parts = split(event.text ?? '');
  known.set(event, parts);
  return parts;
}
