import { t } from '@lingui/core/macro';
import type { AgentRoomPart } from '@tsynapse/api';
import { endGoesBelow, Reveal, Section, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { useQuery } from '@tanstack/react-query';
import { XStack, YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

import { inThousands } from './room';

type Kind = AgentRoomPart['kind'];

const nameOf = (kind: Kind): string => {
  const names: Partial<Record<Kind, string>> = {
    messages: t`What you and the agent wrote`,
    results: t`What tools returned`,
    files: t`Attached files`,
    memory: t`Memory files`,
    tools: t`Descriptions of tools`,
    skills: t`Skills and helpers`,
    instructions: t`Instructions of the agent`,
    reserve: t`Kept for summing up`,
    free: t`Free`,
  };
  return names[kind] ?? t`Everything else`;
};

function useRoomParts(sessionId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.roomParts(sessionId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/room', { params: { path: { sessionId } }, signal }),
      ),
    staleTime: 0,
    retry: false,
  });
}

export function RoomParts({ sessionId }: { readonly sessionId: string }) {
  const { data, error } = useRoomParts(sessionId);
  const { parts = [] } = data ?? {};
  if (error && !isMissing(error)) return <Failure what={t`What fills it`} error={error} />;
  return (
    <Reveal open={parts.length > 0} follows>
      <Section label={t`What fills it`}>
        <YStack gap="$1">
          {parts.map(({ kind, tokens }) => (
            <XStack key={kind} {...endGoesBelow} columnGap="$3">
              <Text {...textBeforeAnEnd()} fontSize="$3" color="$textMuted">
                {nameOf(kind)}
              </Text>
              <Text shrink={0} fontSize="$3" fontVariant={['tabular-nums']}>
                {inThousands(tokens)}
              </Text>
            </XStack>
          ))}
        </YStack>
      </Section>
    </Reveal>
  );
}
