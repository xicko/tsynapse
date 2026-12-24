import { answers as usual, sessionId } from '../src/testing/example-hub.ts';

const start = Date.UTC(2026, 0, 2);
const code = 'const page = await client.query({ queryKey: [cursor], staleTime: 30_000 });\n';
const output = 'ok   package/feed  0.412s  a line of output that a tool printed\n';
const words = 'Some words that need more than one line on a phone. ';
const feedPage = 50;

export const stored = { events: 4_000, notes: 2_000, notifications: 1_000 };

const idOf = (number) => `01940000-0000-7000-8000-${String(number).padStart(12, '0')}`;
const at = (minutes) => new Date(start + minutes * 60_000).toISOString();

const answerOf = (step) =>
  [
    `## Step ${step}`,
    'The **reader** in `feed.ts` keeps too much. Two things:',
    '1. The list holds every page.\n2. The cache is never cleared.',
    `\`\`\`ts\n${code.repeat(14)}\`\`\``,
    '| File | Lines |\n|---|---|\n| feed.ts | 120 |\n| row.tsx | 88 |',
  ].join('\n\n');

function eventAt(sequence) {
  const event = { sequence, at: at(sequence / 6) };
  const place = sequence % 10;
  if (place === 1) return { ...event, kind: 'prompt', text: `Please look at step ${sequence}.` };
  if (place === 2 || place === 9) return { ...event, kind: 'message', text: answerOf(sequence) };
  const tool = { ...event, tool: 'Bash', call: `call-${sequence + (sequence % 2)}` };
  return sequence % 2 === 1
    ? { ...tool, kind: 'tool', detail: `pnpm test --filter feed ${sequence}` }
    : { ...tool, kind: 'result', text: output.repeat(40) };
}

const noteAt = (number) => ({
  id: idOf(number),
  deviceId: 'laptop',
  deviceName: 'laptop',
  body: words.repeat(1 + (number % 5)),
  createdAt: at(number * 7),
});

const notificationAt = (number) => ({
  id: idOf(number),
  deviceId: 'phone',
  platform: 'android',
  appId: `com.example.app${number % 9}`,
  appName: `App ${number % 9}`,
  title: `Message ${number}`,
  body: words.repeat(1 + (number % 3)),
  postedAt: at(number * 7),
});

const feedOf = (count, itemAt) => (asked) => {
  const newest = asked.has('cursor') ? Number(asked.get('cursor')) - 1 : count;
  const items = Array.from({ length: Math.min(feedPage, newest) }, (_, index) =>
    itemAt(newest - index),
  );
  const oldest = newest - items.length + 1;
  return { items, ...(oldest > 1 ? { nextCursor: String(oldest) } : {}) };
};

export function longLists() {
  const path = `/agent-sessions/${sessionId}`;
  let lastSequence = stored.events;
  const session = () => ({ ...usual[path], state: 'working', lastSequence });
  return {
    answers: {
      ...usual,
      '/notes': feedOf(stored.notes, noteAt),
      '/notifications': feedOf(stored.notifications, notificationAt),
      '/agent-sessions': () => ({ items: [session()] }),
      [path]: session,
      [`${path}/events`]: (asked) => {
        const after = Number(asked.get('after') ?? 0);
        const count = Math.min(Number(asked.get('limit') ?? 100), lastSequence - after);
        const items = Array.from({ length: count }, (_, index) => eventAt(after + index + 1));
        return { items };
      },
    },
    write: (count) => {
      lastSequence += count;
    },
  };
}
