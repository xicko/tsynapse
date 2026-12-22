import type { AgentSession } from '@tsynapse/api';
import { ArrowUp, RotateCcw, Square } from '@tamagui/lucide-icons';
import { confirm } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { Button, Spinner, View, XStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { startHref } from '../agent-routes';
import { MultilineField } from '../multiline-field';
import { Notice } from '../notice';
import { hasEnded } from '../overview/arrange-sessions';
import { wasRefused } from '../refused';

import { useSendMessage, useStopSession } from './session-queries';

const messageLimit = 100_000;

type ComposerProps = { readonly session: AgentSession; readonly computer: string };

type RoundButtonProps = {
  readonly label: string;
  readonly icon: typeof ArrowUp;
  readonly busy: boolean;
  readonly disabled?: boolean;
  readonly primary?: boolean;
  readonly onPress: () => void;
};

function SquareButton({
  label,
  icon: Icon,
  busy,
  disabled = false,
  primary = false,
  onPress,
}: RoundButtonProps) {
  const off = busy || disabled;
  return (
    <Button
      aria-label={label}
      width={44}
      p={0}
      themeInverse={primary}
      icon={busy ? <Spinner color="$color" /> : <Icon size={20} />}
      disabled={off}
      aria-disabled={off}
      aria-busy={busy}
      opacity={disabled ? 0.4 : 1}
      onPress={onPress}
    />
  );
}

function Failure({ what, error }: { readonly what: string; readonly error: unknown }) {
  if (!error) return null;
  return (
    <Notice
      tone="error"
      title={wasRefused(error) ? `${what}: failed` : `${what}: not confirmed`}
      message={failureMessage(error)}
    />
  );
}

export function Composer({ session, computer }: ComposerProps) {
  const [text, setText] = useState('');
  const message = useSendMessage(session.id);
  const stop = useStopSession(session.id);
  const ended = hasEnded(session);
  const blank = text.trim() === '';

  const send = () => {
    if (blank || message.isPending) return;
    message.mutate(text, {
      onSuccess: () => setText((current) => (current === text ? '' : current)),
    });
  };
  const askAndStop = async () => {
    const sure = await confirm({
      title: 'Stop this agent?',
      message: `What it does on ${computer} ends at once. A message can start it again later.`,
      confirmLabel: 'Stop',
    });
    if (sure) stop.mutate(undefined);
  };

  return (
    <>
      <Failure what="Message" error={message.error} />
      <Failure what="Stop" error={stop.error} />
      <XStack gap="$2" items="flex-end">
        {ended ? (
          <SquareButton
            label="Start again with the same settings"
            icon={RotateCcw}
            busy={false}
            onPress={() => router.push(startHref(session.id))}
          />
        ) : (
          <SquareButton
            label="Stop the agent"
            icon={Square}
            busy={stop.isPending}
            onPress={() => void askAndStop()}
          />
        )}
        <View flex={1} minW={0}>
          <MultilineField
            label="Message to the agent"
            labelShown={false}
            placeholder={ended ? 'Send a message to go on' : 'Message'}
            value={text}
            onChangeText={setText}
            onSubmit={send}
            maxLength={messageLimit}
            minH={44}
            maxH={160}
            rows={1}
          />
        </View>
        <SquareButton
          label="Send the message"
          icon={ArrowUp}
          primary
          busy={message.isPending}
          disabled={blank}
          onPress={send}
        />
      </XStack>
    </>
  );
}
