import type { WaitingMessageList } from '@tsynapse/api';

export type Held = NonNullable<WaitingMessageList['held']>;

const sendOne = 'Send one now, and the rest goes out turn by turn after it.';

const reasons: Readonly<Record<Held, (computer: string) => string>> = {
  stopped: () => `Waits, because the turn was stopped. ${sendOne}`,
  failed: () => `Waits, because the last turn failed. ${sendOne}`,
  unanswered: () => `Waits, because nobody answered the agent in time. ${sendOne}`,
  limit: () => `Waits, because the usage limit was reached. ${sendOne}`,
  refused: (computer) => `Waits, because ${computer} refused the next message. ${sendOne}`,
  old: () => `Waits, because the next message is older than 24 hours. ${sendOne}`,
  editing: () => 'Waits, because somebody edits the next message.',
  outdated: (computer) =>
    `Waits, because ${computer} runs an older version of tsyn. Update it, or send the messages now.`,
};

export const describeHeld = (held: Held, computer: string): string => reasons[held](computer);
