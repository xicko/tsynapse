import { t } from '@lingui/core/macro';
import { ApiError } from '@tsynapse/api';
import { ArrowUp, ChevronDown, MessageCircleQuestion, X } from '@tamagui/lucide-icons';
import { Button, IconButton, Reveal, scale, Swap, Text } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { View, XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { givesWay } from '@/components/giving-way';
import { useStillShown } from '@/components/use-still-shown';
import { useCaret } from '@/drafts/use-caret';
import { useDraft } from '@/drafts/use-draft';
import { failureMessage } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';
import { hubNeedsUpdate } from '@/hub/needs-update';
import { wasRefused } from '@/hub/refused';
import { showFailure } from '@/hub/show-failure';
import { useOffline } from '@/hub/use-offline';
import { useNow } from '@/time/use-now';

import { useAccountCheck } from '../accounts/account-queries';
import { AttachArea } from '../attachments/attach-area';
import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import { isAttachmentGone } from '../attachments/gone';
import { useAttachments } from '../attachments/use-attachments';
import { MultilineField } from '../multiline-field';
import { openSession } from '../open-agent';
import { useStart } from '../start/start-queries';
import { useComputers } from '../use-computers';
import { useProviderAt } from '../use-providers';
import { MicrophoneButton } from '../voice/microphone-button';
import { offersVoice, useHasRecording, useVoice } from '../voice/use-voice';
import { WithVoice } from '../voice/voice-strip';

import { questionDraft, useAskBoxStore } from './ask-box-store';
import { NobodyAnswers } from './nobody-answers';
import { useAnswerer, useQuestionChoices } from './question-queries';
import { targetOf, whatToKnow, whoAnswers } from './question-words';
import { openWhoAnswers } from './who-answers-sheet';

const longestQuestion = 100_000;
const mostLines = 6;

function AskFailure({ error }: { readonly error: unknown }) {
  if (!error) return null;
  const isSure = wasRefused(error) || (error instanceof ApiError && error.status === 503);
  return (
    <Notice
      tone="error"
      title={isSure ? t`Nobody was asked` : t`Not confirmed`}
      message={[failureMessage(error), !isSure && t`Press it again, it is asked only once.`]
        .filter(Boolean)
        .join(' ')}
    />
  );
}

type ChoicesProps = { readonly choices: ReturnType<typeof useQuestionChoices> };

function WhyNot({ choices: { data, error, refetch } }: ChoicesProps) {
  if (data) return data.items.length === 0 ? <NobodyAnswers obstacles={data.obstacles} /> : null;
  if (!error) return null;
  if (isMissing(error)) {
    return <Notice {...hubNeedsUpdate} />;
  }
  return (
    <YStack gap="$2" items="flex-start">
      <Notice
        tone="error"
        title={t`Could not find out who can answer`}
        message={failureMessage(error)}
      />
      <Button look="outline" onPress={() => void refetch()}>
        {t`Try again`}
      </Button>
    </YStack>
  );
}

function WhoLine({ words, canChange }: { readonly words: string; readonly canChange: boolean }) {
  return (
    <Button
      look="ghost"
      height="auto"
      minH="$true"
      px="$2"
      ml="$-2"
      justify="flex-start"
      disabled={!canChange}
      opacity={1}
      aria-label={canChange ? t`Change who answers. ${words}` : words}
      onPress={openWhoAnswers}
    >
      <XStack flex={1} minW={0} items="center" gap="$1">
        <Text shrink={1} minW={0} text="left" fontSize="$2" color="$textMuted" numberOfLines={2}>
          {words}
        </Text>
        {canChange ? (
          <View shrink={0}>
            <ChevronDown size="$icon.small" color="$textMuted" />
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
  const attachments = useAttachments(questionDraft);
  const caret = useCaret(questionDraft);
  const voice = useVoice(questionDraft);
  const start = useStart((asked) => {
    forgetIfStill(asked.prompt);
    attachments.forgetSent(asked.attachments ?? []);
  });
  const shown = useStillShown();
  const toKnow = known && whatToKnow(known.items, chosen, nameOf, now);
  const isBlank = text.trim() === '' && attachments.isEmpty;
  const isReady = first !== undefined && !isBlank && attachments.isUploaded;
  useAccountCheck(useIsFocused());

  const ask = () => {
    if (!first || !isReady || start.isPending) return;
    const target = targetOf(first, chosen, offered);
    const { ids } = attachments;
    const question = {
      start: { prompt: text, targets: [target], ...(ids.length > 0 ? { attachments: ids } : {}) },
      key: keyFor(text, JSON.stringify([target, ids])),
    };
    void start.mutateOnce(question)?.then(
      ({ items: [asked] }) => {
        if (!shown.current) return;
        onClose();
        if (asked) openSession(asked.id);
      },
      (error: unknown) => {
        if (isAttachmentGone(error)) attachments.uploadAll();
        if (shown.current) void choices.refetch();
        else showFailure(t`Your question was not asked`, error);
      },
    );
  };

  const words = () => {
    if (offline) return t`No connection to the hub`;
    if (first) return whoAnswers(first, nameOf);
    return known || choices.error ? '' : t`Looking for who can answer…`;
  };

  return (
    <YStack gap="$2">
      <AttachedStrip
        shown={attachments.shown}
        onRemove={attachments.remove}
        onTryAgain={attachments.tryAgain}
      />
      <WithVoice voice={voice} mostLines={mostLines} below>
        <View shrink={givesWay.early} minH="$true">
          <MultilineField
            isDraft
            label={t`Your question`}
            labelShown={false}
            placeholder={t`Ask anything, or give a small job`}
            autoFocus
            value={text}
            onChangeText={setText}
            onSubmit={ask}
            takesKey={(key) => {
              if (key === 'Escape') onClose();
              return key === 'Escape';
            }}
            maxLength={longestQuestion}
            minH={scale.size.true}
            mostLines={mostLines}
            pl={scale.size.true}
            {...(offersVoice ? { pr: scale.size.true } : {})}
            {...caret}
          />
          <View position="absolute" l={0} b={0}>
            <AttachButton
              look="ghost"
              count={attachments.shown.length}
              onPicked={attachments.add}
            />
          </View>
          {offersVoice ? <MicrophoneButton voice={voice} label={t`Speak a question`} /> : null}
        </View>
      </WithVoice>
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
        <IconButton label={t`Close the question`} icon={X} onPress={onClose} look="secondary" />
        <IconButton
          label={t`Ask`}
          icon={ArrowUp}
          look="primary"
          busy={start.isPending}
          disabled={!isReady}
          onPress={ask}
        />
      </XStack>
    </YStack>
  );
}

export function AskButton() {
  const open = useAskBoxStore((state) => state.open);
  const show = useAskBoxStore((state) => state.show);
  const hide = useAskBoxStore((state) => state.hide);
  const { text } = useDraft(questionDraft);
  const { isEmpty } = useAttachments(questionDraft);
  const hasRecording = useHasRecording(questionDraft);
  const hasBegun = text.trim() !== '' || hasRecording || !isEmpty;
  return (
    <IconButton
      {...(open || hasBegun ? { look: 'selected' as const } : { iconColor: '$textMuted' as const })}
      label={hasBegun ? t`Continue with your question` : t`Ask anything`}
      icon={MessageCircleQuestion}
      iconSize="$icon.standard"
      aria-expanded={open}
      onPress={open ? hide : show}
    />
  );
}

export function AskPart() {
  const open = useAskBoxStore((state) => state.open);
  const times = useAskBoxStore((state) => state.times);
  const hide = useAskBoxStore((state) => state.hide);
  return (
    <Reveal open={open} inGap="$2">
      <AttachArea draftName={questionDraft} to={t`your question`} onlyInside>
        <AskField key={times} onClose={hide} />
      </AttachArea>
    </Reveal>
  );
}
