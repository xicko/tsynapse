import { t } from '@lingui/core/macro';
import { IconButton, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import type { AgentSession } from '@tsynapse/api';
import { X } from '@tamagui/lucide-icons';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { showFailure } from '@/hub/show-failure';
import { useNow } from '@/time/use-now';

import { HeadPart } from '../room/head-part';

import { useStopLoop } from './loop-queries';
import { howOften, loopsInShort, whenNext, type Loop } from './loop-words';

type StopButtonProps = { readonly sessionId: string; readonly loop: Loop };

function StopButton({ sessionId, loop }: StopButtonProps) {
  const stop = useStopLoop(sessionId, loop.id);
  const prompt = revealHidden(loop.prompt);
  return (
    <IconButton
      label={t`Stop the loop: ${prompt}`}
      icon={X}
      iconSize="$icon.standard"
      busy={stop.isPending || stop.isSuccess}
      onPress={() =>
        stop.mutate(undefined, {
          onError: (error) => showFailure(t`The loop was not stopped`, error),
        })
      }
    />
  );
}

type LoopsProps = { readonly sessionId: string; readonly loops: readonly Loop[] };

type LoopsBarProps = LoopsProps & { readonly open: boolean; readonly onToggle: () => void };

function LoopsBar({ sessionId, loops, open, onToggle }: LoopsBarProps) {
  const now = useNow();
  const [first] = loops;
  if (!first) return null;
  const state = `${loopsInShort(loops)}, ${whenNext(first, now)}`;
  const prompt = revealHidden(first.prompt);
  const action = open ? t`Hide the loops` : t`Show the loops`;
  return (
    <PageColumn kind="text" px="$2">
      <XStack items="center">
        <View flex={1} minW={0}>
          <FoldHead dense open={open} name={`${action}. ${state}: ${prompt}`} onToggle={onToggle}>
            <XStack items="center" gap="$3">
              <Text shrink={0} fontSize="$2" fontWeight="600">
                {state}
              </Text>
              <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={1}>
                {prompt}
              </Text>
            </XStack>
          </FoldHead>
        </View>
        {loops.length === 1 ? (
          <StopButton key={first.id} sessionId={sessionId} loop={first} />
        ) : null}
      </XStack>
    </PageColumn>
  );
}

function LoopRow({ loop, sessionId, isAlone }: StopButtonProps & { readonly isAlone: boolean }) {
  const now = useNow();
  return (
    <XStack role="listitem" items="center" gap="$2">
      <YStack flex={1} minW={0} gap="$1">
        <Text fontSize="$3">{revealHidden(loop.prompt)}</Text>
        <Text fontSize="$2" color="$textMuted">
          {`${howOften(loop)}, ${whenNext(loop, now)}`}
        </Text>
      </YStack>
      {isAlone ? null : <StopButton sessionId={sessionId} loop={loop} />}
    </XStack>
  );
}

function LoopList({ sessionId, loops }: LoopsProps) {
  return (
    <PageColumn kind="text" role="list" pr="$2" pt="$2" pb="$3" gap="$3">
      {loops.map((loop) => (
        <LoopRow key={loop.id} sessionId={sessionId} loop={loop} isAlone={loops.length === 1} />
      ))}
    </PageColumn>
  );
}

type SessionLoopsProps = { readonly session: Pick<AgentSession, 'id' | 'loops'> };

export function SessionLoops({ session: { id, loops = [] } }: SessionLoopsProps) {
  return (
    <HeadPart
      name="loops"
      isThere={loops.length > 0}
      bar={(open, onToggle) => (
        <LoopsBar sessionId={id} loops={loops} open={open} onToggle={onToggle} />
      )}
      whole={<LoopList sessionId={id} loops={loops} />}
    />
  );
}
