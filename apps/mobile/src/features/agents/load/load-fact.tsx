import type { AgentSession } from '@tsynapse/api';

import { Fact } from '@/components/facts';

import { useAgentLoad } from './load-queries';
import { memoryShown, percentShown } from './load-words';

const lookInterval = 5_000;

export function LoadFact({ session: { id, nodeId, state } }: { readonly session: AgentSession }) {
  const { data } = useAgentLoad({
    every: lookInterval,
    nodeId,
    enabled: state !== 'stopped' && state !== 'failed',
  });
  const load = data?.items
    .flatMap(({ sessions }) => sessions)
    .find(({ sessionId }) => sessionId === id);
  if (!load) return null;
  return (
    <Fact label="Takes" icon="load">
      {`${percentShown(load.processor)} of the processor, ${memoryShown(load.memory)} of memory`}
    </Fact>
  );
}
