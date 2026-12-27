import { t } from '@lingui/core/macro';
import type { AgentTodo } from '@tsynapse/api';
import {
  CalendarClock,
  Check,
  Clock,
  FlaskConical,
  Hand,
  MessageCircleQuestion,
  PenLine,
  SendHorizontal,
} from '@tamagui/lucide-icons';
import {
  Button,
  Group,
  type MenuItem,
  Reveal,
  Row,
  RowButton,
  scale,
  showMenu,
  Text,
  withoutPicture,
} from '@tsynapse/ui';
import { pickMoment } from '@tsynapse/ui/dates/moment-field';
import { useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { shortTime } from '@/time/format-time';

import { MultilineField } from '../multiline-field';
import { openSession } from '../open-agent';

import { laterTimes, momentText } from './later-times';
import { authorOf, kindWords } from './todo-words';
import { useSettling } from './use-settling';

const icons = { question: MessageCircleQuestion, try: FlaskConical, do: Hand } as const;
const wordsLimit = 4_000;
const shortChoice = 30;

type PartProps = {
  readonly todo: AgentTodo;
  readonly settling: ReturnType<typeof useSettling>;
};

function Sentence({ todo, now }: { readonly todo: AgentTodo; readonly now: number }) {
  const { kind, sessionId, sequence, goesOn } = todo;
  const Icon = icons[kind];
  const text = revealHidden(todo.text);
  const about = [kindWords[kind], authorOf(todo), shortTime(todo.createdAt, now)]
    .filter(Boolean)
    .join(' · ');
  return (
    <RowButton
      title={text}
      label={t`${text} ${about}. Show it in the conversation`}
      onPress={() => openSession(sessionId, sequence)}
    >
      <View pt="$0.5" shrink={0}>
        <Icon size={scale.icon.standard} color="$textMuted" />
      </View>
      <YStack flex={1} minW={0} gap="$1">
        <Text text="left" fontSize="$3" fontWeight="500">
          {text}
        </Text>
        <Text text="left" fontSize="$2" color="$textMuted">
          {about}
        </Text>
        {goesOn ? (
          <Text text="left" fontSize="$2" color="$textMuted">
            {t`It goes on as soon as this is done.`}
          </Text>
        ) : null}
      </YStack>
    </RowButton>
  );
}

function LongChoices({ todo, settling }: PartProps) {
  return todo.choices.map((choice, index) => (
    <Row
      key={choice}
      title={revealHidden(choice)}
      icon={withoutPicture('an answer is only its words')}
      label={t`Answer: ${revealHidden(choice)}`}
      trailing={null}
      busy={settling.taking === index}
      disabled={settling.isPending && settling.taking !== index}
      onPress={() => settling.take(index)}
    />
  ));
}

function ShortChoices({ todo, settling }: PartProps) {
  return todo.choices.map((choice, index) => (
    <Button
      key={choice}
      look="outline"
      px="$3"
      aria-label={t`Answer: ${revealHidden(choice)}`}
      busy={settling.taking === index}
      disabled={settling.isPending && settling.taking !== index}
      onPress={() => settling.take(index)}
    >
      {revealHidden(choice)}
    </Button>
  ));
}

function OwnWords({ todo, settling }: PartProps) {
  const { draft, isSending, isPending, send } = settling;
  return (
    <YStack px="$4" pb="$3" gap="$2">
      <MultilineField
        isDraft
        label={t`Your answer to: ${revealHidden(todo.text)}`}
        labelShown={false}
        placeholder={t`In your own words`}
        value={draft.text}
        onChangeText={draft.setText}
        onSubmit={send}
        autoFocus
        maxLength={wordsLimit}
        minH={scale.size[10]}
      />
      <Button
        look="primary"
        self="flex-end"
        icon={SendHorizontal}
        busy={isSending}
        disabled={draft.text.trim() === '' || (isPending && !isSending)}
        onPress={send}
      >
        {t`Send`}
      </Button>
    </YStack>
  );
}

export function TodoCard({ todo, now }: { readonly todo: AgentTodo; readonly now: number }) {
  const settling = useSettling(todo);
  const [writes, setWrites] = useState(settling.draft.text !== '');
  const { isPending, isTicking, finish, dismiss, putAway } = settling;
  const isQuestion = todo.kind === 'question';
  const text = revealHidden(todo.text);
  const isShort = todo.choices.every((choice) => choice.length <= shortChoice);
  const parts = { todo, settling };
  const askWhen = async () => {
    const earliest = momentText(new Date());
    const moment = await pickMoment({ title: t`Put away until`, earliest });
    if (moment) putAway(new Date(moment));
  };
  const later = (): readonly MenuItem[] => [
    ...laterTimes(Date.now()).map((time) => ({
      name: time.name,
      label: time.label,
      icon: Clock,
      run: () => putAway(time.at),
    })),
    {
      name: 'own',
      label: t`Another day and time…`,
      icon: CalendarClock,
      run: () => void askWhen(),
    },
    ...(isQuestion
      ? [{ name: 'dismiss', label: t`Needs no answer`, icon: Check, run: dismiss }]
      : []),
  ];
  return (
    <Group>
      <Sentence todo={todo} now={now} />
      {isShort ? null : <LongChoices {...parts} />}
      <XStack px="$4" pt={isShort ? 0 : '$3'} pb="$3" gap="$2" flexWrap="wrap">
        {isShort ? <ShortChoices {...parts} /> : null}
        {isQuestion ? null : (
          <Button
            look="outline"
            px="$3"
            icon={Check}
            aria-label={t`Done: ${text}`}
            busy={isTicking}
            disabled={isPending && !isTicking}
            onPress={finish}
          >
            {t`Done`}
          </Button>
        )}
        <Button
          look="outline"
          px="$3"
          icon={PenLine}
          aria-label={
            isQuestion ? t`Answer in your own words: ${text}` : t`Write in your own words: ${text}`
          }
          aria-expanded={writes}
          disabled={isPending}
          onPress={() => setWrites(!writes)}
        >
          {isQuestion ? t`Answer` : t`Write`}
        </Button>
        <Button
          look="outline"
          px="$3"
          icon={Clock}
          aria-label={t`Ask me later: ${text}`}
          aria-haspopup="menu"
          disabled={isPending}
          onPress={(event) => showMenu(t`Ask me later`, later(), event)}
        >
          {t`Later`}
        </Button>
      </XStack>
      <Reveal open={writes}>
        <OwnWords {...parts} />
      </Reveal>
    </Group>
  );
}
