import type { AgentSession } from '@tsynapse/api';
import { ArrowUp, RotateCcw, Square } from '@tamagui/lucide-icons';
import { Button, confirm } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View, XStack } from 'tamagui';

import { useDraft } from '@/drafts/use-draft';

import { startHref } from '../agent-routes';
import { MultilineField } from '../multiline-field';
import { hasEnded } from '../overview/arrange-sessions';

import { Failure } from './failure';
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
      look={primary ? 'primary' : 'secondary'}
      icon={<Icon size={20} />}
      disabled={off}
      busy={busy}
      opacity={disabled ? 0.4 : 1}
      onPress={onPress}
    />
  );
}

export function Composer({ session, computer }: ComposerProps) {
  const { text, setText, forgetIfStill, keyFor } = useDraft(`agent/${session.id}`);
  const message = useSendMessage(session.id, forgetIfStill);
  const stop = useStopSession(session.id);
  const ended = hasEnded(session);
  const waits = session.continues !== undefined;
  const blank = text.trim() === '';

  const send = () => {
    if (blank || message.isPending) return;
    message.mutate({ text, key: keyFor(text) });
  };
  const askAndStop = async () => {
    const sure = await confirm({
      title: waits ? 'Do not wait?' : 'Stop this agent?',
      message: waits
        ? 'The agent does not go on by itself. A message can start it again later.'
        : `What it does on ${computer} ends at once. A message can start it again later.`,
      confirmLabel: waits ? 'Do not wait' : 'Stop',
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
            label={waits ? 'Do not wait' : 'Stop the agent'}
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
            tallest={160}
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
