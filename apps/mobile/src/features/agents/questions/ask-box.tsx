import { ApiError } from '@tsynapse/api';
import { ArrowUp, ChevronDown, MessageCircleQuestion, X } from '@tamagui/lucide-icons';
import { Button, Reveal, SmoothHeight, Swap } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { useState } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { useDraft } from '@/drafts/use-draft';
import { failureMessage } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';
import { useOffline } from '@/hub/use-offline';
import { useNow } from '@/time/use-now';

import { useAccountCheck } from '../accounts/account-queries';
import { MultilineField } from '../multiline-field';
import { Notice } from '../notice';
import { openSession } from '../open-agent';
import { wasRefused } from '../refused';
import { SquareButton } from '../sessions/square-button';
import { useStart } from '../start/start-queries';
import { useComputers } from '../use-computers';
import { useProviderAt } from '../use-providers';

import { NobodyAnswers } from './nobody-answers';
import { useAnswerer, useQuestionChoices } from './question-queries';
import { targetOf, whatToKnow, whoAnswers } from './question-words';
import { openWhoAnswers } from './who-answers-sheet';

const questionDraft = 'question';
const longestQuestion = 100_000;
const tallestField = 160;

function AskFailure({ error }: { readonly error: unknown }) {
  if (!error) return null;
  const isSure = wasRefused(error) || (error instanceof ApiError && error.status === 503);
  return (
    <Notice
      tone="error"
      title={isSure ? 'Nobody was asked' : 'Not confirmed'}
      message={`${failureMessage(error)}${isSure ? '' : ' Press it again, it is asked only once.'}`}
    />
  );
}

type ChoicesProps = { readonly choices: ReturnType<typeof useQuestionChoices> };

function WhyNot({ choices: { data, error, refetch } }: ChoicesProps) {
  if (data) return data.items.length === 0 ? <NobodyAnswers obstacles={data.obstacles} /> : null;
  if (!error) return null;
  if (isMissing(error)) {
    return (
      <Notice
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which cannot take questions yet."
      />
    );
  }
  return (
    <YStack gap="$2" items="flex-start">
      <Notice
        tone="error"
        title="Could not find out who can answer"
        message={failureMessage(error)}
      />
      <Button look="outline" onPress={() => void refetch()}>
        Try again
      </Button>
    </YStack>
  );
}

function WhoLine({ words, canChange }: { readonly words: string; readonly canChange: boolean }) {
  return (
    <Button
      look="ghost"
      height="auto"
      minH={44}
      px="$2"
      ml={-8}
      justify="flex-start"
      disabled={!canChange}
      opacity={1}
      aria-label={canChange ? `Change who answers. ${words}` : words}
      onPress={openWhoAnswers}
    >
      <XStack flex={1} minW={0} items="center" gap="$1">
        <Text shrink={1} minW={0} text="left" fontSize="$2" color="$textMuted" numberOfLines={2}>
          {words}
        </Text>
        {canChange ? (
          <View shrink={0}>
            <ChevronDown size={14} color="$textMuted" />
          </View>
        ) : null}
      </XStack>
    </Button>
  );
}

function AskField({ onClose }: { readonly onClose: () => void }) {
  const { text, setText, forgetIfStill, keyFor } = useDraft(questionDraft);
  const { nameOf } = useComputers();
  const offline = useOffline();
  const now = useNow();
  const choices = useQuestionChoices();
  const chosen = useAnswerer();
  const known = choices.isPlaceholderData || offline ? undefined : choices.data;
  const first = known?.items[0];
  const offered = useProviderAt(first);
  const start = useStart(({ prompt }) => forgetIfStill(prompt));
  const toKnow = known && whatToKnow(known.items, chosen, nameOf, now);
  const isReady = first !== undefined && text.trim() !== '';
  useAccountCheck(useIsFocused());

  const ask = () => {
    if (!first || !isReady || start.isPending) return;
    const target = targetOf(first, chosen, offered);
    start.mutate(
      { start: { prompt: text, targets: [target] }, key: keyFor(text, JSON.stringify(target)) },
      {
        onSuccess: ({ items: [asked] }) => {
          onClose();
          if (asked) openSession(asked.id);
        },
        onError: () => void choices.refetch(),
      },
    );
  };

  const words = () => {
    if (offline) return 'No connection to the hub';
    if (first) return whoAnswers(first, nameOf);
    return known || choices.error ? '' : 'Looking for who can answer…';
  };

  return (
    <YStack gap="$2">
      <MultilineField
        label="Your question"
        labelShown={false}
        placeholder="Ask anything, or give a small job"
        autoFocus
        value={text}
        onChangeText={setText}
        onSubmit={ask}
        takesKey={(key) => {
          if (key === 'Escape') onClose();
          return key === 'Escape';
        }}
        maxLength={longestQuestion}
        minH={72}
        tallest={tallestField}
      />
      <Reveal open={toKnow !== undefined} inGap="$2">
        <Text fontSize="$2" color="$warningText">
          {toKnow}
        </Text>
      </Reveal>
      <WhyNot choices={choices} />
      <AskFailure error={start.error} />
      <XStack items="center" gap="$2">
        <View flex={1} minW={0}>
          <Swap at={words()}>
            {words() ? <WhoLine words={words()} canChange={first !== undefined} /> : null}
          </Swap>
        </View>
        <SquareButton label="Close the question" icon={X} busy={false} onPress={onClose} />
        <SquareButton
          label="Ask"
          icon={ArrowUp}
          primary
          busy={start.isPending}
          disabled={!isReady}
          onPress={ask}
        />
      </XStack>
    </YStack>
  );
}

function AskButton({ onPress }: { readonly onPress: () => void }) {
  const { text } = useDraft(questionDraft);
  const begun = text.trim();
  return (
    <Button
      look="outline"
      width="100%"
      minH={44}
      px="$3.5"
      justify="flex-start"
      aria-label={begun ? 'Go on with your question' : 'Ask anything'}
      onPress={onPress}
    >
      <XStack flex={1} minW={0} items="center" gap="$2.5">
        <MessageCircleQuestion size={18} color="$textMuted" />
        <Text
          flex={1}
          minW={0}
          text="left"
          fontSize="$3"
          color={begun ? '$color' : '$textMuted'}
          numberOfLines={1}
        >
          {begun || 'Ask anything'}
        </Text>
      </XStack>
    </Button>
  );
}

export function AskBox() {
  const [open, setOpen] = useState(false);
  return (
    <SmoothHeight>
      <Swap at={open ? 'field' : 'button'}>
        {open ? (
          <AskField onClose={() => setOpen(false)} />
        ) : (
          <AskButton onPress={() => setOpen(true)} />
        )}
      </Swap>
    </SmoothHeight>
  );
}
