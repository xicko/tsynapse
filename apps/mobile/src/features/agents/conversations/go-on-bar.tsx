import { t } from '@lingui/core/macro';
import { ArrowUp } from '@tamagui/lucide-icons';
import type { AgentConversation } from '@tsynapse/api';
import { IconButton, Problem, scale, Text } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { useStillShown } from '@/components/use-still-shown';
import { useDraft } from '@/drafts/use-draft';
import { failureMessage } from '@/hub/failure';
import { wasRefused } from '@/hub/refused';
import { showFailure } from '@/hub/show-failure';

import { BottomBar } from '../bottom-bar';
import { MultilineField } from '../multiline-field';
import { providerName } from '../names';
import { openSession } from '../open-agent';

import { useGoOn } from './conversation-queries';

const promptLimit = 100_000;

type GoOnBarProps = { readonly nodeId: string; readonly conversation: AgentConversation };

export function GoOnBar({ nodeId, conversation: { id, provider } }: GoOnBarProps) {
  const { text, setText, forgetIfStill, keyFor, renewKey } = useDraft(`conversation/${id}`);
  const goOn = useGoOn(nodeId, id);
  const shown = useStillShown();
  const isBlank = text.trim() === '';

  const send = () => {
    if (isBlank || goOn.isPending) return;
    void goOn.mutateOnce({ prompt: text, key: keyFor(text) })?.then(
      (made) => {
        forgetIfStill(text);
        if (shown.current) openSession(made.id);
      },
      (error: unknown) => {
        if (wasRefused(error)) renewKey();
        if (!shown.current) showFailure(t`The new session did not start`, error);
      },
    );
  };

  return (
    <BottomBar>
      {goOn.error ? <Problem>{failureMessage(goOn.error)}</Problem> : null}
      <XStack items="flex-end" gap="$2">
        <View flex={1} minW={0}>
          <MultilineField
            isDraft
            label={t`Continue with ${{ agent: providerName(provider) }}`}
            labelShown={false}
            placeholder={t`Message to continue`}
            value={text}
            onChangeText={setText}
            onSubmit={send}
            maxLength={promptLimit}
            minH={scale.size.true}
            mostLines={6}
          />
        </View>
        <IconButton
          label={t`Continue in a new session`}
          icon={ArrowUp}
          look="primary"
          busy={goOn.isPending}
          disabled={isBlank}
          onPress={send}
        />
      </XStack>
      <Text fontSize="$1" color="$textMuted">
        {t`Continues in a new session with a copy. This conversation stays as it is.`}
      </Text>
    </BottomBar>
  );
}
