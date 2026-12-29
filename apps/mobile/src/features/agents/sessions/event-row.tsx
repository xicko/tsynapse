import { t } from '@lingui/core/macro';
import type { AgentEvent } from '@tsynapse/api';
import { Reveal, Text } from '@tsynapse/ui';
import { memo } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { clockTime } from '@/time/format-time';

import { AskedRow } from '../approvals/asked-row';
import { AttachmentsShown } from '../attachments/attachments-shown';
import { PageCard } from '../pages/page-card';
import { PictureCard } from '../pictures/picture-card';
import { RewindButton } from '../rewind/rewind-button';
import { FoldableText } from '../text/foldable-text';

import { isFolded, letterOf } from './letters/letter';
import { LetterRow } from './letters/letter-row';

type EventProps = { readonly id: string; readonly event: AgentEvent; readonly now: number };

const stateTexts: Readonly<Record<string, string>> = {
  starting: t`Starting`,
  working: t`Working`,
  waiting: t`Waits for your answer`,
  idle: t`Finished, your turn`,
  stopped: t`Stopped`,
  failed: t`Failed`,
};

const senders: Readonly<Record<string, string>> = {
  automatic: t`Sent by the hub`,
  scheduled: t`Sent at its time, as you planned`,
  rule: t`Sent by a rule`,
  repair: t`Sent by itself, for a pull request`,
  hand_over: t`Sent by the hub at the usage limit`,
  manager: t`From the manager, another agent`,
  opinion: t`Sent by the hub, as you asked`,
};

function Prompt({ id, event, now }: EventProps) {
  const { detail = '', text } = event;
  const letter = letterOf(event);
  if (letter && isFolded(letter)) {
    return <LetterRow id={id} event={event} letter={letter} now={now} />;
  }
  const shown = letter?.said ?? text;
  const sender = senders[detail] ?? t`You`;
  return (
    <YStack
      self="flex-end"
      maxW="90%"
      p="$3"
      gap="$1"
      rounded="$4"
      {...(letter
        ? { borderWidth: '$line.hairline', borderColor: '$borderColor' }
        : { bg: '$field' })}
    >
      <XStack items="center" justify="space-between" gap="$2">
        <Text shrink={1} fontSize="$1" color="$textMuted">
          {`${sender}, ${clockTime(event.at, now)}`}
        </Text>
        <RewindButton event={event} />
      </XStack>
      <AttachmentsShown attachments={event.attachments} />
      {shown ? (
        <FoldableText id={id} kind="prose">
          {shown}
        </FoldableText>
      ) : null}
    </YStack>
  );
}

function StateChange({ event, now }: EventProps) {
  const { text = '', tool, detail, at } = event;
  const said = detail || (stateTexts[text] ?? text);
  const change = tool
    ? [tool, said].filter(Boolean).join(': ')
    : said.charAt(0).toUpperCase() + said.slice(1);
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
    <YStack pl="$3" borderLeftWidth="$line.strong" borderColor="$dangerBorder" gap="$2">
      <FoldableText id={id} kind="prose" color="$dangerText">
        {event.text ?? ''}
      </FoldableText>
      <AttachmentsShown attachments={event.attachments} />
    </YStack>
  );
}

function Unread({ open }: { readonly open: boolean }) {
  return (
    <Reveal open={open}>
      <View pt="$1" items="flex-end">
        <Text fontSize="$1" color="$textMuted">
          {t`Read when this step ends`}
        </Text>
      </View>
    </Reveal>
  );
}

type EventRowProps = EventProps & { readonly isUnread?: boolean | undefined };

export const EventRow = memo(function EventRow({ isUnread = false, ...props }: EventRowProps) {
  const { kind, asked, attachments, at } = props.event;
  if (asked) return <AskedRow asked={asked} attachments={attachments} at={at} now={props.now} />;
  if (kind === 'prompt') {
    return (
      <>
        <Prompt {...props} />
        <Unread open={isUnread} />
      </>
    );
  }
  if (kind === 'page') return <PageCard event={props.event} now={props.now} />;
  if (kind === 'picture') return <PictureCard event={props.event} now={props.now} />;
  return kind === 'error' ? <Problem {...props} /> : <StateChange {...props} />;
});
