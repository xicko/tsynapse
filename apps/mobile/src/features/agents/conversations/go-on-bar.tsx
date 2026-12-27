import { ArrowUp } from '@tamagui/lucide-icons';
import type { AgentConversation } from '@tsynapse/api';
import { IconButton, Problem, scale } from '@tsynapse/ui';
import { Text, View, XStack } from 'tamagui';

import { useDraft } from '@/drafts/use-draft';
import { failureMessage } from '@/hub/failure';

import { BottomBar } from '../bottom-bar';
import { MultilineField } from '../multiline-field';
import { providerName } from '../names';
import { openSession } from '../open-agent';
import { wasRefused } from '../refused';

import { useGoOn } from './conversation-queries';

const promptLimit = 100_000;

type GoOnBarProps = { readonly nodeId: string; readonly conversation: AgentConversation };

export function GoOnBar({ nodeId, conversation: { id, provider } }: GoOnBarProps) {
  const { text, setText, forgetIfStill, keyFor, renewKey } = useDraft(`conversation/${id}`);
  const goOn = useGoOn(nodeId, id);
  const isBlank = text.trim() === '';

  const send = () => {
    if (isBlank || goOn.isPending) return;
    goOn.mutate(
      { prompt: text, key: keyFor(text) },
      {
        onSuccess: (made) => {
          forgetIfStill(text);
          openSession(made.id);
        },
        onError: (error) => {
          if (wasRefused(error)) renewKey();
        },
      },
    );
  };

  return (
    <BottomBar>
      {goOn.error ? <Problem>{failureMessage(goOn.error)}</Problem> : null}
      <XStack items="flex-end" gap="$2">
        <View flex={1} minW={0}>
          <MultilineField
            label={`Go on with ${providerName(provider)}`}
            labelShown={false}
            placeholder="Message to go on"
            value={text}
            onChangeText={setText}
            onSubmit={send}
            maxLength={promptLimit}
            minH={scale.size.true}
            tallest={160}
          />
        </View>
        <IconButton
          label="Go on in a new session"
          icon={ArrowUp}
          look="primary"
          busy={goOn.isPending}
          disabled={isBlank}
          onPress={send}
        />
      </XStack>
      <Text fontSize="$1" color="$textMuted">
        Goes on in a new session with a copy. This conversation stays as it is.
      </Text>
    </BottomBar>
  );
}
