import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, ids } from './basics.ts';

export const artifactAnswers = {
  '/agent-sessions/{sessionId}/artifacts': {
    items: [
      {
        id: idOf(701),
        sessionId: ids.session,
        kind: 'page',
        title: 'How the cart works',
        fileName: 'cart.html',
        sequence: 5,
        at: at(-12),
        reviewed: false,
        contentId: ids.agentPage,
      },
      {
        id: idOf(702),
        sessionId: ids.session,
        kind: 'document',
        title: 'What is left to do before the shop opens',
        fileName: 'plan.md',
        sequence: 4,
        at: at(-40),
        reviewed: false,
        address: '~/notes/plan.md',
      },
      {
        id: idOf(703),
        sessionId: ids.session,
        kind: 'picture',
        title: 'The checkout at 360 px, before and after',
        fileName: 'checkout.png',
        sequence: 3,
        at: at(-95),
        reviewed: true,
        contentId: ids.agentPage,
      },
      {
        id: idOf(704),
        sessionId: ids.session,
        kind: 'file',
        title: 'app-release.apk',
        fileName: 'app-release.apk',
        sequence: 2,
        at: at(-1500),
        reviewed: true,
        recipient: 'phone',
      },
    ],
  },
} satisfies Partial<EveryAnswer>;
