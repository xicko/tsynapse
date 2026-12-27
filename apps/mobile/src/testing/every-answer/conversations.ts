import type { AgentConversation } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, ids } from './basics.ts';

const conversation: AgentConversation = {
  id: ids.conversation,
  provider: 'claude',
  title: 'Compare the two carts',
  directory: '/projects/shop',
  startedAt: at(-300),
  changedAt: at(-290),
};

export const conversationAnswers = {
  '/agent-conversations': {
    complete: true,
    elsewhere: 2,
    items: [
      {
        conversation,
        excerpt: {
          kind: 'message',
          position: 0,
          match: 'words',
          before: 'Here are some ',
          after: ' that an agent wrote in a terminal',
        },
      },
      { conversation: { ...conversation, id: idOf(13), provider: 'codex' } },
    ],
  },
  '/agent-conversations/{conversationId}': {
    conversation,
    items: [
      { position: 0, kind: 'prompt', text: 'Compare the two carts', at: at(-300) },
      { position: 900, kind: 'message', text: 'Both add up **now**.', steps: 4, at: at(-290) },
    ],
  },
} satisfies Partial<EveryAnswer>;
