import type { AgentHelper } from '@tsynapse/api';

import { Text } from '@tsynapse/ui';
import { timeTaken } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { stepsText } from './helper-words';

const second = 1_000;

function Work({ helper, until }: { readonly helper: AgentHelper; readonly until: number }) {
  return (
    <Text shrink={0} fontSize="$1" color="$textMuted" fontVariant={['tabular-nums']}>
      {`${stepsText(helper.steps)} · ${timeTaken(helper.startedAt, until)}`}
    </Text>
  );
}

function WorkSoFar({ helper }: { readonly helper: AgentHelper }) {
  return <Work helper={helper} until={useNow(second)} />;
}

export function WorkOf({ helper }: { readonly helper: AgentHelper }) {
  if (helper.endedAt) return <Work helper={helper} until={Date.parse(helper.endedAt)} />;
  return <WorkSoFar helper={helper} />;
}
