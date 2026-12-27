import { t } from '@lingui/core/macro';
import type { WaitingMessageList } from '@tsynapse/api';

export type Held = NonNullable<WaitingMessageList['held']>;

const sendOne = t`Send one now, and the rest goes out turn by turn after it.`;

const reasons: Readonly<Record<Held, (computer: string) => string>> = {
  stopped: () => t`Waits, because the turn was stopped. ${sendOne}`,
  failed: () => t`Waits, because the last turn failed. ${sendOne}`,
  unanswered: () => t`Waits, because nobody answered the agent in time. ${sendOne}`,
  limit: () => t`Waits, because the usage limit was reached. ${sendOne}`,
  refused: (computer) => t`Waits, because ${computer} refused the next message. ${sendOne}`,
  old: () => t`Waits, because the next message is older than 24 hours. ${sendOne}`,
  editing: () => t`Waits, because somebody edits the next message.`,
  outdated: (computer) =>
    t`Waits until you update tsynapse on ${computer}. Or send the messages now.`,
};

export const describeHeld = (held: Held, computer: string): string => reasons[held](computer);
