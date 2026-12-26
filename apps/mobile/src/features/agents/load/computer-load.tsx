import type { ComputerLoad as Load, SessionLoad } from '@tsynapse/api';
import { Card, Group, Row, Section } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { isMissing } from '@/hub/is-missing';
import { useTellMissing } from '@/queries/missing-parts';

import { workplaceName } from '../names';
import { openSession } from '../open-agent';
import { useSession } from '../sessions/session-queries';
import { revealHidden } from '../text/plain-text';

import { ComputerLimit } from './computer-limit';
import { DivisionBar } from './division-bar';
import { HeavyQueue } from './heavy-queue';
import { memoryDivision, memoryShown, percentShown, processorDivision } from './load-words';

function SessionRow({ sessionId, processor, memory }: SessionLoad) {
  const query = useSession(sessionId);
  const { data: session, error } = query;
  useTellMissing(query, 'names of agents');
  const title = session ? revealHidden(session.title) : isMissing(error) ? 'Unknown agent' : '…';
  const detail = session && workplaceName(session);
  const share = percentShown(processor);
  const held = memoryShown(memory);
  return (
    <Row
      title={title}
      titleLines={1}
      detail={detail}
      label={[title, detail, `${share} of the processor`, `${held} of memory`]
        .filter(Boolean)
        .join(', ')}
      trailing={
        <YStack items="flex-end">
          <Text fontSize="$3" fontWeight="600" fontVariant={['tabular-nums']}>
            {share}
          </Text>
          <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
            {held}
          </Text>
        </YStack>
      }
      onPress={() => openSession(sessionId)}
    />
  );
}

const newestFirst = (a: SessionLoad, b: SessionLoad) => b.sessionId.localeCompare(a.sessionId);

type ComputerLoadProps = { readonly name: string; readonly load: Load };

export function ComputerLoad({ name, load }: ComputerLoadProps) {
  const { count } = load.processor;
  return (
    <Section label={name}>
      <Card gap="$4" testID="computer-load">
        <DivisionBar
          title="Processor"
          whole={count === 1 ? '1 thread' : `${count} threads`}
          division={processorDivision(load)}
        />
        <DivisionBar
          title="Memory"
          whole={memoryShown(load.memory.total)}
          division={memoryDivision(load)}
        />
        {load.limit ? (
          <ComputerLimit name={name} nodeId={load.nodeId} held={load.limit} />
        ) : (
          <Text fontSize="$2" color="$textMuted">
            Agents have no limit here. tsynapse on this computer is too old for one, or it is turned
            off there.
          </Text>
        )}
        {load.sessions.length === 0 ? (
          <Text fontSize="$2" color="$textMuted">
            No agent runs here now.
          </Text>
        ) : null}
      </Card>
      {load.sessions.length > 0 ? (
        <Group>
          {[...load.sessions].sort(newestFirst).map((session) => (
            <SessionRow key={session.sessionId} {...session} />
          ))}
        </Group>
      ) : null}
      <HeavyQueue works={load.heavy ?? []} />
    </Section>
  );
}
