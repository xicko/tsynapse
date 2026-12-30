import { t } from '@lingui/core/macro';
import type { HeavyWork } from '@tsynapse/api';
import { Group, Row, Text, withoutPicture } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { openSession } from '../open-agent';
import { useSession } from '../sessions/session-queries';
import { sessionName } from '../session-name';

const states = { running: t`Runs since`, waiting: t`Waits since` } as const;

type WorkRowProps = { readonly work: HeavyWork; readonly now: number };

function SessionWork({ work, now, sessionId }: WorkRowProps & { readonly sessionId: string }) {
  const { data: session } = useSession(sessionId);
  const detail = [stateOf({ work, now }), session && sessionName(session)];
  return (
    <Row
      title={revealHidden(work.command)}
      titleLines={2}
      icon={withoutPicture('a list of commands, all the same')}
      detail={detail.filter(Boolean).join(' · ')}
      onPress={() => openSession(sessionId)}
    />
  );
}

const stateOf = ({ work: { state, since }, now }: WorkRowProps) =>
  `${states[state]} ${clockTime(since, now)}`;

function OwnWork({ work, now }: WorkRowProps) {
  return (
    <LinedRow flexDirection="column" items="stretch" gap="$0.5">
      <Text fontSize="$3" fontWeight="500" numberOfLines={2}>
        {revealHidden(work.command)}
      </Text>
      <Text fontSize="$2" color="$textMuted">
        {t`${{ state: stateOf({ work, now }) }} · Not from an agent`}
      </Text>
    </LinedRow>
  );
}

export function HeavyQueue({ works }: { readonly works: readonly HeavyWork[] }) {
  const now = useNow();
  if (works.length === 0) return null;
  return (
    <YStack gap="$2" testID="heavy-queue">
      <Text px="$1" fontSize="$2" color="$textMuted">{t`Heavy work, in turns`}</Text>
      <Group>
        {works.map((work, place) =>
          work.sessionId ? (
            <SessionWork key={place} work={work} now={now} sessionId={work.sessionId} />
          ) : (
            <OwnWork key={place} work={work} now={now} />
          ),
        )}
      </Group>
    </YStack>
  );
}
