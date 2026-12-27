import { YStack } from 'tamagui';

import { SessionCard } from '@/features/agents/overview/session-card';
import { PageCard } from '@/features/agents/pages/page-card';
import { PictureCard } from '@/features/agents/pictures/picture-card';
import { StateLine } from '@/features/agents/session-state';
import { letterOf } from '@/features/agents/sessions/letters/letter';
import { LetterRow } from '@/features/agents/sessions/letters/letter-row';
import { DiffView } from '@/features/agents/sessions/steps/diff-view';
import { StepRow } from '@/features/agents/sessions/steps/step-row';
import { SessionTasks } from '@/features/agents/tasks/session-tasks';
import { AnswerText } from '@/features/agents/text/answer-text';
import { FoldableText } from '@/features/agents/text/foldable-text';
import { NoteBubble } from '@/features/notes/note-bubble';
import { roomBeside } from '@/features/notes/room-beside';
import { useContentSize, useHasSidebar } from '@/navigation/layout-store';

import {
  changeFrom,
  deviceWith,
  eventWith,
  letterFrom,
  markdownFrom,
  mockNow,
  newsFrom,
  sessionWith,
} from '../mock-parts';
import { State, type ShownProps, type SpecimenGroup } from '../specimen';

const sessionStates = ['working', 'waiting', 'idle', 'stopped', 'failed'] as const;
const lineColors = [
  '$infoText',
  '$warningText',
  '$successText',
  '$dangerText',
  '$textMuted',
] as const;
const taskStates = ['done', 'working', 'pending'] as const;

function Answers({ data }: ShownProps) {
  return <AnswerText whole>{markdownFrom(data)}</AnswerText>;
}

function Foldable({ data }: ShownProps) {
  const lines = Array.from({ length: 9 }, () => data.line).join('\n');
  return (
    <FoldableText id="gallery" kind="code">
      {lines}
    </FoldableText>
  );
}

function Steps({ data }: ShownProps) {
  const begun = { kind: 'tool', tool: 'Bash', action: 'run', about: data.line } as const;
  const started = eventWith('', { ...begun, detail: `command: ${data.address}` });
  const shared = { sessionId: 'gallery', now: mockNow };
  const result = eventWith(data.text, { kind: 'result' });
  const failed = eventWith(data.problem, { kind: 'result', detail: 'failed' });
  return (
    <YStack>
      <StepRow {...shared} step={{ started, ended: undefined, notes: [], isOver: false }} />
      <StepRow {...shared} step={{ started, ended: result, notes: [], isOver: true }} />
      <StepRow {...shared} step={{ started, ended: failed, notes: [], isOver: true }} />
    </YStack>
  );
}

function Diffs({ data }: ShownProps) {
  return <DiffView id="gallery-diff" change={changeFrom(data)} isOnlyOne />;
}

function Letters({ data }: ShownProps) {
  const events = [
    eventWith(newsFrom(data), { kind: 'prompt', detail: 'crew' }),
    eventWith(newsFrom({ ...data, items: data.items.slice(0, 1) }), {
      kind: 'prompt',
      detail: 'crew',
    }),
    eventWith(data.text, { kind: 'prompt', detail: 'crew' }),
    eventWith(letterFrom(data), { kind: 'prompt', detail: 'manager' }),
  ];
  return (
    <YStack px="$2">
      {events.map((event, index) => {
        const letter = letterOf(event);
        return letter ? (
          <LetterRow
            key={index}
            id={`gallery-letter-${index}`}
            event={event}
            letter={letter}
            now={mockNow}
          />
        ) : null;
      })}
    </YStack>
  );
}

function Pages({ data }: ShownProps) {
  return <PageCard event={eventWith(data.line, { kind: 'page' })} now={mockNow} />;
}

function Pictures({ data }: ShownProps) {
  return <PictureCard event={eventWith(data.line, { kind: 'picture' })} now={mockNow} />;
}

function Tasks({ data }: ShownProps) {
  const items = data.items.map(({ title }, index) => ({
    text: title,
    state: taskStates[Math.min(index, taskStates.length - 1)] ?? 'pending',
  }));
  return <SessionTasks rests tasks={{ items, done: 1, total: items.length }} />;
}

function Lines({ data }: ShownProps) {
  return (
    <YStack gap="$2">
      {lineColors.map((color) => (
        <StateLine key={color} label={data.line} color={color} />
      ))}
    </YStack>
  );
}

function Cards({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      {sessionStates.map((state, index) => (
        <SessionCard
          key={state}
          session={sessionWith(data.items[index % data.items.length]?.title ?? '', state, {
            prompt: data.text,
          })}
          computer={data.labels[0] ?? ''}
          standstill={undefined}
          news={index === 2}
          now={mockNow}
        />
      ))}
    </YStack>
  );
}

function Notes({ data }: ShownProps) {
  const sender = data.items[0]?.title ?? '';
  const device = deviceWith(sender, 'linux');
  const room = roomBeside(useContentSize().width, 1, useHasSidebar());
  const shared = { sender, room, menu: [], startsRun: true, endsRun: true };
  return (
    <YStack>
      <NoteBubble
        {...shared}
        own={false}
        device={{ ...device, config: { ...device.config, character: 'owl' } }}
        body={data.line}
        foot="5 min"
      />
      <NoteBubble {...shared} own body={data.text} foot="5 min" />
      <State name="only a link">
        <NoteBubble {...shared} own body="https://example.com/guides/a-long-read?from=phone" />
      </State>
    </YStack>
  );
}

export const messages: SpecimenGroup = {
  title: 'Messages of agents, and chat',
  specimens: [
    { name: 'AnswerText', of: 'agents', Shown: Answers },
    { name: 'FoldableText', of: 'agents', Shown: Foldable },
    { name: 'StepRow', of: 'agents', Shown: Steps },
    { name: 'LetterRow', of: 'agents', Shown: Letters },
    { name: 'DiffView', of: 'agents', Shown: Diffs },
    { name: 'PageCard', of: 'agents', Shown: Pages },
    { name: 'PictureCard', of: 'agents', Shown: Pictures },
    { name: 'SessionTasks', of: 'agents', Shown: Tasks },
    { name: 'StateLine', of: 'agents', Shown: Lines },
    { name: 'SessionCard', of: 'agents', Shown: Cards },
    { name: 'NoteBubble', of: 'notes', Shown: Notes },
  ],
};
