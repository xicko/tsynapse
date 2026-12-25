import type { AgentEvent } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { memo, useEffect, useState } from 'react';
import { View } from 'react-native';

import { gap } from '../sessions/timeline-list-props';
import { AnswerText } from '../text/answer-text';

import { isLeaving, type LiveBlocks, type ShownBlock } from './live-blocks';
import { useLiveText } from './use-live-text';
import { useRevealed } from './use-revealed';

type LiveMessageProps = {
  readonly live: LiveBlocks;
  readonly id: string;
  readonly block: ShownBlock | undefined;
  readonly event: AgentEvent | undefined;
};

export const LiveMessage = memo(function LiveMessage({ live, id, block, event }: LiveMessageProps) {
  const written = useLiveText(live, id);
  const [appears] = useState(() => live.isNew(id));
  const isOver = event !== undefined || block?.end !== undefined;
  const { shown, isBehind } = useRevealed(event ? (event.text ?? '') : written, isOver);
  const leaves = !event && block !== undefined && isLeaving(block);

  useEffect(() => live.enter(id), [live, id]);

  return (
    <Reveal open={!leaves} appears={appears} follows>
      <View style={{ paddingTop: gap }} aria-busy={!event || isBehind}>
        <AnswerText live={!event || isBehind} sequence={event?.sequence}>
          {shown.trimEnd()}
        </AnswerText>
      </View>
    </Reveal>
  );
});
