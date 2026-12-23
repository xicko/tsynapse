import type { AgentEvent } from '@tsynapse/api';
import { memo, type ReactElement } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { clockTime } from '@/time/format-time';

import { FoldableText } from '../text/foldable-text';
import { PlainText } from '../text/plain-text-view';

type EventProps = { readonly id: string; readonly event: AgentEvent; readonly now: number };

const stateTexts: Readonly<Record<string, string>> = {
  starting: 'Starting',
  working: 'Working',
  waiting: 'Waits for your answer',
  idle: 'Finished, your turn',
  stopped: 'Stopped',
  failed: 'Failed',
};

function Prompt({ id, event, now }: EventProps) {
  return (
    <YStack self="flex-end" maxW="90%" p="$3" gap="$1" rounded="$4" bg="$field">
      <Text fontSize="$1" color="$textMuted">
        {`${event.detail === 'automatic' ? 'Sent by the hub' : 'You'}, ${clockTime(event.at, now)}`}
      </Text>
      <FoldableText id={id} kind="prose">
        {event.text ?? ''}
      </FoldableText>
    </YStack>
  );
}

function Message({ id, event }: EventProps) {
  return (
    <FoldableText id={id} kind="prose">
      {event.text ?? ''}
    </FoldableText>
  );
}

function ToolCall({ id, event }: EventProps) {
  return (
    <YStack pl="$3" borderLeftWidth={2} borderColor="$infoBorder" gap="$1">
      <PlainText fontSize="$2" fontWeight="600">
        {event.tool || 'Tool'}
      </PlainText>
      {event.detail ? (
        <FoldableText id={id} kind="code" fontSize="$1" color="$textMuted">
          {event.detail}
        </FoldableText>
      ) : null}
    </YStack>
  );
}

function ToolResult({ id, event }: EventProps) {
  const failed = event.detail === 'failed';
  return (
    <YStack
      pl="$3"
      borderLeftWidth={2}
      borderColor={failed ? '$dangerBorder' : '$borderStrong'}
      gap="$1"
    >
      <PlainText fontSize="$1" color={failed ? '$dangerText' : '$textMuted'}>
        {`${event.tool || 'Tool'} ${failed ? 'failed' : 'answered'}`}
      </PlainText>
      {event.text ? (
        <FoldableText id={id} kind="code" fontSize="$1" color="$textMuted">
          {event.text}
        </FoldableText>
      ) : null}
    </YStack>
  );
}

function StateChange({ event, now }: EventProps) {
  const { text = '', tool, detail, at } = event;
  const change = [tool, detail || (stateTexts[text] ?? text)].filter(Boolean).join(': ');
  return (
    <XStack justify="center" py="$1">
      <PlainText fontSize="$1" color="$textMuted" text="center">
        {`${change} · ${clockTime(at, now)}`}
      </PlainText>
    </XStack>
  );
}

function Problem({ id, event }: EventProps) {
  return (
    <YStack pl="$3" borderLeftWidth={2} borderColor="$dangerBorder">
      <FoldableText id={id} kind="prose" color="$dangerText">
        {event.text ?? ''}
      </FoldableText>
    </YStack>
  );
}

const views = {
  prompt: Prompt,
  message: Message,
  tool: ToolCall,
  result: ToolResult,
  state: StateChange,
  error: Problem,
} as const satisfies Record<AgentEvent['kind'], (props: EventProps) => ReactElement>;

export const EventRow = memo(function EventRow({ id, event, now }: EventProps) {
  const View = views[event.kind];
  return <View id={id} event={event} now={now} />;
});
