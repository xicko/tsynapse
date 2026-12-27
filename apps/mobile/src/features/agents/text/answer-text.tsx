import { memo, useMemo, useState } from 'react';
import { YStack } from 'tamagui';

import { deservesCopying, type AnswerPart } from './answer-parts';
import { Blocks } from './answer/answer-blocks';
import { AnswerFooter } from './answer/answer-footer';
import type { Copied } from './answer/copy-and-quote';
import { useShownPart } from './answer/shown-part';
import { finished, grown } from './markdown/growing';

const partsOfAnAnswer = 4_000;
const partsOfARow = 1_000;

type AnswerFrameProps = AnswerPart & {
  readonly parts: number;
  readonly live?: boolean;
  readonly what?: Copied;
};

function AnswerFrame({
  blocks,
  copies,
  sequence,
  parts,
  live = false,
  what = 'answer',
}: AnswerFrameProps) {
  const { shown, more } = useShownPart(blocks, parts);
  return (
    <YStack gap="$3" minW={0} maxW="100%">
      <Blocks blocks={shown} growing={live} />
      {more}
      <AnswerFooter copies={copies} what={what} sequence={sequence} live={live} />
    </YStack>
  );
}

function useBlocks(text: string, live: boolean) {
  const [growing, setGrowing] = useState(() => (live ? grown(undefined, text) : undefined));
  if (live && growing?.text !== text) setGrowing(grown(growing, text));
  const whole = useMemo(() => (live ? undefined : finished(growing, text)), [live, growing, text]);
  return whole ?? growing?.blocks ?? [];
}

type AnswerTextProps = {
  readonly children: string;
  readonly live?: boolean;
  readonly whole?: boolean;
  readonly what?: Copied;
  readonly sequence?: number | undefined;
};

export function AnswerText({
  children,
  live = false,
  whole = false,
  what = 'answer',
  sequence,
}: AnswerTextProps) {
  const blocks = useBlocks(children, live);
  const [wasLive] = useState(live);
  const copies = deservesCopying(blocks) ? children : undefined;
  const parts = wasLive || whole ? Infinity : partsOfAnAnswer;
  return (
    <AnswerFrame
      blocks={blocks}
      copies={copies}
      sequence={sequence}
      parts={parts}
      live={live}
      what={what}
    />
  );
}

export const AnswerPartText = memo(function AnswerPartText({
  part,
}: {
  readonly part: AnswerPart;
}) {
  return <AnswerFrame {...part} parts={partsOfARow} />;
});
