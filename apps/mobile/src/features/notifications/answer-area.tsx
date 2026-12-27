import { t } from '@lingui/core/macro';
import type { Notification, NotificationButton } from '@tsynapse/api';
import { Send } from '@tamagui/lucide-icons';
import { Button, confirm, IconButton, Reveal, showToast, Text } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { useStillShown } from '@/components/use-still-shown';
import { useDraft } from '@/drafts/use-draft';
import { wasRefused } from '@/features/agents/refused';
import { newId } from '@/features/files/transfers/transfer';
import { failureMessage } from '@/hub/failure';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { useAnswer } from './answer-queries';
import { wordsFor } from './answer-words';
import { ChatAround } from './chat-around';
import { appNameOf, headingOf } from './notification-text';
import { offerOf, type Offer } from './same-message';

const longestAnswer = 4_000;
const tallestField = 120;

type AnswerProblemProps = {
  readonly answer: ReturnType<typeof useAnswer>;
  readonly deviceName: string | undefined;
};

function wordsForError(error: unknown) {
  const isRefused = wasRefused(error);
  return {
    title: isRefused ? t`Nothing was sent` : t`Not confirmed`,
    message: isRefused
      ? failureMessage(error)
      : [failureMessage(error), t`Send it again, it arrives only once.`].join(' '),
  };
}

function AnswerProblem({ answer: { data, error, isPending }, deviceName }: AnswerProblemProps) {
  const words = error
    ? wordsForError(error)
    : data && data.outcome !== 'done' && wordsFor(data.outcome, deviceName);
  return (
    <Reveal open={words !== undefined && words !== false && !isPending} inGap="$2">
      {words ? <Notice tone="error" {...words} /> : null}
    </Reveal>
  );
}

type AnswerFormProps = { readonly notification: Notification; readonly offer: Offer };

function AnswerForm({ notification, offer }: AnswerFormProps) {
  const { notificationId, deviceId, answerable, buttons } = offer;
  const { nameOf } = useTailnetDevices();
  const deviceName = nameOf(deviceId);
  const place = deviceName ?? t`the phone`;
  const { text, setText, forgetIfStill, keyFor, renewKey } = useDraft(`answer-${notificationId}`);
  const answer = useAnswer(notificationId);
  const shown = useStillShown();
  const { isPending, variables, error } = answer;
  const sending = isPending ? variables?.body : undefined;
  const isWriting = sending !== undefined && 'text' in sending;
  const pressed = sending && 'button' in sending ? sending.button : undefined;

  const give = async (given: Parameters<typeof answer.mutateOnce>[0], done: string) => {
    try {
      const answered = await answer.mutateOnce(given);
      if (!answered) return undefined;
      const { outcome } = answered;
      if (outcome === 'done') showToast({ title: done });
      else if (!shown.current) {
        const tone = outcome === 'unknown' ? 'warning' : 'error';
        showToast({ ...wordsFor(outcome, deviceName), tone });
      }
      return outcome;
    } catch (problem) {
      const tone = wasRefused(problem) ? 'error' : 'warning';
      if (!shown.current) showToast({ ...wordsForError(problem), tone });
      return undefined;
    }
  };

  const send = async () => {
    if (isPending || text.trim() === '') return;
    const outcome = await give({ key: keyFor(text), body: { text } }, t`Answered on ${place}`);
    if (outcome === 'done') forgetIfStill(text);
    else if (outcome) renewKey();
  };

  const keyToPress = (title: string) => {
    const isSame = variables && 'button' in variables.body && variables.body.button === title;
    return isSame && error && !wasRefused(error) ? variables.key : newId('request');
  };

  const press = async ({ title, harmless }: NotificationButton) => {
    const app = appNameOf(notification);
    const isWanted =
      harmless ||
      (await confirm({
        title: t`Press “${title}”?`,
        message: t`The app ${app} gets it on ${place}. What it does there cannot be undone here.`,
        confirmLabel: t`Press`,
        icon: 'agree',
        because: 'outside',
      }));
    if (!isWanted) return;
    const given = { key: keyToPress(title), body: { button: title } };
    await give(given, t`“${title}” pressed on ${place}`);
  };

  return (
    <YStack gap="$2">
      <Text fontSize="$2" color="$textMuted">
        {t`On ${place}`}
      </Text>
      {answerable ? <ChatAround notificationId={notificationId} /> : null}
      {answerable ? (
        <FieldWithEnd
          label={t`Answer ${{ title: headingOf(notification) }}`}
          labelShown={false}
          placeholder={t`Answer`}
          value={text}
          onChangeText={setText}
          onSubmit={() => void send()}
          tallest={tallestField}
          maxLength={longestAnswer}
          isDraft
          end={
            <IconButton
              label={t`Send the answer`}
              icon={Send}
              busy={isWriting}
              disabled={isPending || text.trim() === ''}
              onPress={() => void send()}
            />
          }
        />
      ) : null}
      {buttons.length > 0 ? (
        <XStack gap="$2" flexWrap="wrap">
          {buttons.map((button) => (
            <Button
              key={button.title}
              look="outline"
              busy={pressed === button.title}
              disabled={isPending}
              onPress={() => void press(button)}
            >
              {button.title}
            </Button>
          ))}
        </XStack>
      ) : null}
      <AnswerProblem answer={answer} deviceName={deviceName} />
    </YStack>
  );
}

export function AnswerArea({ notification }: { readonly notification: Notification }) {
  const offer = offerOf(notification);
  return offer ? (
    <AnswerForm key={offer.notificationId} notification={notification} offer={offer} />
  ) : null;
}
