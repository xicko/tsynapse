import type { AgentSession } from '@tsynapse/api';
import { ArrowUp } from '@tamagui/lucide-icons';
import { View, XStack } from 'tamagui';

import { useDraft } from '@/drafts/use-draft';

import { MultilineField } from '../multiline-field';
import { hasEnded } from '../overview/arrange-sessions';

import { Failure } from './failure';
import { useSendMessage } from './session-queries';
import { SquareButton } from './square-button';
import { StopButton, useStoppedTurn } from './stop-button';
import { useEndingAgent } from './use-ending-agent';

const messageLimit = 100_000;

type ComposerProps = { readonly session: AgentSession; readonly computer: string };

export function Composer({ session, computer }: ComposerProps) {
  const { text, setText, forgetIfStill, keyFor } = useDraft(`agent/${session.id}`);
  const message = useSendMessage(session.id, forgetIfStill);
  const ending = useEndingAgent(session, computer);
  const turn = useStoppedTurn(session, ending);
  const ended = hasEnded(session);
  const blank = text.trim() === '';

  const send = () => {
    if (blank || message.isPending) return;
    message.mutate({ text, key: keyFor(text) });
  };

  return (
    <>
      <Failure what="Message" error={message.error} />
      <Failure what="Stop" error={turn.error} />
      <Failure what="End the agent" error={ending.error} />
      <XStack gap="$2" items="flex-end">
        <StopButton session={session} turn={turn} ending={ending} />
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
