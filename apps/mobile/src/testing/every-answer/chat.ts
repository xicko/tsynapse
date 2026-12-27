import type { EveryAnswer } from './answer-types.ts';
import { at, idOf } from './basics.ts';

const senders = ['Ann', 'Ben', 'Ann', 'Ann'];

export const chatAnswers: Pick<EveryAnswer, '/notifications/{notificationId}/chat'> = {
  '/notifications/{notificationId}/chat': {
    items: senders.map((sender, index) => ({
      id: idOf(595 + index),
      sender,
      body: `Line ${index + 1} of the chat`,
      postedAt: at(-50 + 10 * index),
    })),
  },
};
