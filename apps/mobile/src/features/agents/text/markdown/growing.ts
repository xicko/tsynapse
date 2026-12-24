import type { Block } from './blocks';
import { sureLength } from './held-back';
import { parseBlocks } from './parse-blocks';

export type Growing = {
  readonly text: string;
  readonly whole: readonly Block[];
  readonly blocks: readonly Block[];
};

const nothing: Growing = { text: '', whole: [], blocks: [] };

function withoutLast(blocks: readonly Block[]): readonly Block[] {
  return blocks.slice(0, -1);
}

function continued(blocks: readonly Block[], text: string): readonly Block[] {
  const from = blocks.at(-1)?.start ?? 0;
  return [...withoutLast(blocks), ...parseBlocks(text.slice(from), from)];
}

function reused(before: readonly Block[], after: readonly Block[]): readonly Block[] {
  return after.map((block, index) => {
    const known = before[index];
    const isSame =
      known?.start === block.start && known.kind === block.kind && known.source === block.source;
    return isSame ? known : block;
  });
}

export function finished(before: Growing | undefined, text: string): readonly Block[] {
  if (!before || !text.startsWith(before.text)) return parseBlocks(text);
  return reused(before.blocks, continued(before.whole, text));
}

export function grown(before: Growing | undefined, text: string): Growing {
  const known = before && text.startsWith(before.text) ? before : nothing;
  const whole = continued(known.whole, text.slice(0, text.lastIndexOf('\n') + 1));
  const blocks = continued(whole, text.slice(0, sureLength(text, whole)));
  return { text, whole, blocks: reused(known.blocks, blocks) };
}
