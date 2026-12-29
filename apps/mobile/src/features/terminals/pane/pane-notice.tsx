import { t } from '@lingui/core/macro';
import { Button, Spoken, Text } from '@tsynapse/ui';
import type { Node } from '@tsynapse/api';
import { XStack, YStack } from 'tamagui';

import { WakeOffer } from '@/features/files/wake-offer';
import { useOffline } from '@/hub/use-offline';

import type { ConnectionState } from '../connection/terminal-connection';
import type { OpenTerminal } from '../here/shells-here';

type Action = { readonly label: string; readonly onPress: () => void };
type Notice = {
  readonly title: string;
  readonly message?: string;
  readonly actions?: readonly Action[];
};

type PaneNoticeProps = {
  readonly state: ConnectionState;
  readonly nodeId: Node['id'];
  readonly computer: Node['name'];
  readonly phone: boolean;
  readonly here: OpenTerminal['here'];
  readonly tmux: boolean;
  readonly floats: boolean;
  readonly onRetry: () => void;
  readonly onTakeBack: () => void;
  readonly onJoin: () => void;
  readonly onReplace: (() => void) | undefined;
  readonly onLeave: () => void;
};

const refusedByRoot = 13;
const allowRoot = t`When your root app refused it, allow tsynapse there.`;
const tmuxGoesOn = t`The tmux session continues, unless it was ended or its last program was done.`;

const againLabel = (phone: boolean, tmux: boolean) =>
  phone ? t`Start again` : tmux ? t`Open it again` : t`Open a new one`;

function endedText(phone: boolean, code: number): string {
  if (phone) return code === 0 ? t`The live view ended` : t`The live view ended with code ${code}`;
  return code === 0 ? t`The shell ended` : t`The shell ended with code ${code}`;
}

const floating = {
  position: 'absolute',
  t: '$2',
  l: '$2',
  r: '$2',
  maxW: '$width.narrow',
  mx: 'auto',
} as const;

function noticeOf(
  {
    state,
    computer,
    phone,
    here,
    tmux,
    onRetry,
    onTakeBack,
    onJoin,
    onReplace,
    onLeave,
  }: PaneNoticeProps,
  offline: boolean,
): Notice | undefined {
  const endings = [
    ...(onReplace ? [{ label: againLabel(phone, tmux), onPress: onReplace }] : []),
    { label: t`Leave`, onPress: onLeave },
  ];
  switch (state.kind) {
    case 'open':
      return undefined;
    case 'idle':
    case 'connecting':
      if (here) return undefined;
      return { title: t`Connecting to ${computer}…` };
    case 'away':
      return {
        title: phone
          ? t`The computer that reaches ${computer} is offline, the live view waits for it`
          : t`${computer} is offline, the terminal waits for it`,
        message: t`What you type now is not sent.`,
      };
    case 'waiting':
      return {
        title: offline ? t`This device is offline` : t`Connection lost, trying again…`,
        message: t`What you type now is not sent.`,
        actions: [{ label: t`Try now`, onPress: onRetry }],
      };
    case 'replaced':
      return {
        title: t`Open somewhere else`,
        message: phone
          ? t`Another window or device shows this live view now.`
          : t`Another window or device shows this terminal now.`,
        actions: [
          { label: t`Take it back`, onPress: onTakeBack },
          { label: t`Leave`, onPress: onLeave },
        ],
      };
    case 'locked':
      return {
        title: t`Your phone has to approve this terminal`,
        message: t`Another device opened it on another computer.`,
        actions: [
          { label: t`Ask the phone`, onPress: onJoin },
          { label: t`Leave`, onPress: onLeave },
        ],
      };
    case 'refused':
      return {
        title: t`The hub did not accept this app`,
        message: t`Update the app and the hub to the same version.`,
        actions: [
          { label: t`Try again`, onPress: onTakeBack },
          { label: t`Leave`, onPress: onLeave },
        ],
      };
    case 'gone':
      if (tmux)
        return { title: t`This terminal no longer exists`, message: tmuxGoesOn, actions: endings };
      return {
        title: phone ? t`This live view no longer exists` : t`This terminal no longer exists`,
        message: here
          ? t`It was closed.`
          : t`It was closed, its computer started again, or nobody looked at it for long.`,
        actions: endings,
      };
    case 'exited':
      if (tmux) return { title: t`Left tmux`, message: tmuxGoesOn, actions: endings };
      return {
        title: endedText(phone, state.exitCode),
        ...(here === 'root' && state.exitCode === refusedByRoot ? { message: allowRoot } : {}),
        actions: endings,
      };
  }
}

export function PaneNotice(props: PaneNoticeProps) {
  const notice = noticeOf(props, useOffline());
  if (!notice) return null;
  const { title, message, actions = [] } = notice;
  return (
    <YStack
      {...(props.floats ? floating : { m: '$2' })}
      gap="$2"
      p="$3"
      rounded="$4"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      bg="$background"
    >
      <Spoken role="status" gap="$2">
        <Text fontWeight="600">{title}</Text>
        {message ? (
          <Text fontSize="$2" color="$textMuted">
            {message}
          </Text>
        ) : null}
      </Spoken>
      {props.state.kind === 'away' && !props.phone ? (
        <WakeOffer
          computer={{ id: props.nodeId, connected: false }}
          inGap="$2"
          then={t`After sleep this terminal continues.`}
        />
      ) : null}
      {actions.length > 0 ? (
        <XStack gap="$2" flexWrap="wrap">
          {actions.map(({ label, onPress }, index) => (
            <Button
              key={label}
              height="$true"
              look={index === 0 ? 'primary' : 'secondary'}
              onPress={onPress}
            >
              {label}
            </Button>
          ))}
        </XStack>
      ) : null}
    </YStack>
  );
}
