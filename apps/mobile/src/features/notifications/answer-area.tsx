import type { Notification, NotificationButton } from '@tsynapse/api';
import { Send } from '@tamagui/lucide-icons';
import { Button, confirm, IconButton, Reveal, showToast } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { Text, XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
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

function AnswerProblem({ answer: { data, error, isPending }, deviceName }: AnswerProblemProps) {
  const isRefused = wasRefused(error);
  const words = error
    ? {
        title: isRefused ? 'Nothing was sent' : 'Not confirmed',
        message: `${failureMessage(error)}${isRefused ? '' : ' Send it again, it arrives only once.'}`,
      }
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
  const there = `on ${deviceName ?? 'the phone'}`;
  const { text, setText, forgetIfStill, keyFor, renewKey } = useDraft(`answer-${notificationId}`);
  const answer = useAnswer(notificationId);
  const { isPending, variables, error } = answer;
  const sending = isPending ? variables?.body : undefined;
  const isWriting = sending !== undefined && 'text' in sending;
  const pressed = sending && 'button' in sending ? sending.button : undefined;

  const send = () => {
    if (isPending || text.trim() === '') return;
    answer.mutate(
      { key: keyFor(text), body: { text } },
      {
        onSuccess: ({ outcome }) => {
          if (outcome === 'done') {
            forgetIfStill(text);
            showToast({ title: `Answered ${there}` });
          } else renewKey();
        },
      },
    );
  };

  const keyToPress = (title: string) => {
    const isSame = variables && 'button' in variables.body && variables.body.button === title;
    return isSame && error && !wasRefused(error) ? variables.key : newId('request');
  };

  const press = async ({ title, harmless }: NotificationButton) => {
    const isWanted =
      harmless ||
      (await confirm({
        title: `Press “${title}”?`,
        message: `The app ${appNameOf(notification)} gets it ${there}. What it does there cannot be undone here.`,
        confirmLabel: 'Press',
      }));
    if (!isWanted) return;
    answer.mutate(
      { key: keyToPress(title), body: { button: title } },
      {
        onSuccess: ({ outcome }) => {
          if (outcome === 'done') showToast({ title: `“${title}” pressed ${there}` });
        },
      },
    );
  };

  return (
    <YStack gap="$2">
      <Text fontSize="$2" color="$textMuted">
        {`On ${deviceName ?? 'the phone'}`}
      </Text>
      {answerable ? <ChatAround notificationId={notificationId} /> : null}
      {answerable ? (
        <FieldWithEnd
          label={`Answer ${headingOf(notification)}`}
          labelShown={false}
          placeholder="Answer"
          value={text}
          onChangeText={setText}
          onSubmit={send}
          tallest={tallestField}
          maxLength={longestAnswer}
          isDraft
          end={
            <IconButton
              label="Send the answer"
              icon={Send}
              busy={isWriting}
              disabled={isPending || text.trim() === ''}
              onPress={send}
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
