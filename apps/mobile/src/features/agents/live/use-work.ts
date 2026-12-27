import { t } from '@lingui/core/macro';
import type { AgentEvent, AgentSession } from '@tsynapse/api';
import { useState } from 'react';

import { helpersWork } from '../helpers/helper-words';
import type { Step } from '../sessions/steps/step';
import { doingOf } from '../sessions/steps/words';
import { endsTurn } from '../sessions/timeline-rows';

import type { LiveState } from './live-blocks';
import type { LiveKind } from './live-frames';
import { currentTurn, lastTurnTook } from './turn-time';
import { useLate } from './use-late';

const usual = t`Working`;
const calmBeforeUsual = 400;
const waitsForLastEvents = 3_000;

const endings = {
  idle: { sign: 'done', word: t`Done`, wordAfter: (time: string) => t`Done in ${time}` },
  failed: { sign: 'failed', word: t`Failed`, wordAfter: (time: string) => t`Failed after ${time}` },
  stopped: {
    sign: 'stopped',
    word: t`Stopped`,
    wordAfter: (time: string) => t`Stopped after ${time}`,
  },
} as const;

type Ending = (typeof endings)[keyof typeof endings];

type WorkShown = {
  readonly sign: 'waiting' | 'working' | Ending['sign'];
  readonly caption: string;
};

export type Work = WorkShown & { readonly isShown: boolean };

export type WorkOptions = {
  readonly session: AgentSession;
  readonly events: readonly AgentEvent[];
  readonly step: Step | undefined;
  readonly standsStill: boolean;
  readonly live: LiveState;
};

export function openBlock({ blocks }: LiveState, kind: LiveKind): string | undefined {
  return blocks.findLast((block) => block.kind === kind && !block.end)?.id;
}

function nowDoing({ session, step, live }: WorkOptions): string | undefined {
  if (session.state === 'starting') return t`Starting`;
  if (session.state !== 'working') return undefined;
  if (openBlock(live, 'thinking') !== undefined) return t`Thinking`;
  if (openBlock(live, 'message') !== undefined) return t`Writing`;
  if (openBlock(live, 'checking') !== undefined) return t`Checking if this step is safe`;
  return (step && doingOf(step)) ?? usual;
}

function endingOf({ state, helpers = 0, continues, unanswered }: AgentSession) {
  if (helpers > 0 || continues || unanswered) return undefined;
  return state === 'idle' || state === 'failed' || state === 'stopped' ? endings[state] : undefined;
}

function useBeginning(events: readonly AgentEvent[], isBusy: boolean): string | undefined {
  const [known, setKnown] = useState<string>();
  const { beganAt, isWhole } = currentTurn(events);
  const last = events.at(-1);
  const goesOn = isBusy && last !== undefined && !endsTurn(last);
  if (goesOn && isWhole && beganAt !== known) setKnown(beganAt);
  return known;
}

export function useWork(options: WorkOptions): Work {
  const { session, events, standsStill } = options;
  const now = nowDoing(options);
  const doing = useLate(now, now === usual ? calmBeforeUsual : 0);
  const helpers = session.helpers ? helpersWork(session.helpers) : undefined;
  const isBusy = doing !== undefined || helpers !== undefined;
  const beganAt = useBeginning(events, isBusy);
  const ending = endingOf(session);
  const isRead = (events.at(-1)?.sequence ?? 0) >= session.lastSequence;
  const hasWork = useLate(isBusy, ending && !isRead ? waitsForLastEvents : 0);

  const [shown, setShown] = useState<WorkShown & { readonly hasWorked: boolean }>({
    sign: 'waiting',
    caption: '',
    hasWorked: false,
  });
  const show = ({ sign, caption }: WorkShown) => {
    if (sign === shown.sign && caption === shown.caption) return;
    setShown({ sign, caption, hasWorked: true });
  };
  const isOver = ending !== undefined && !hasWork && shown.hasWorked && isRead;
  if (isBusy) {
    show({ sign: 'working', caption: [doing, helpers].filter(Boolean).join(' · ') });
  } else if (isOver) {
    const took = lastTurnTook(events, beganAt);
    const { sign, word, wordAfter } = ending;
    show({ sign, caption: took === undefined ? word : wordAfter(took) });
  }
  return { sign: shown.sign, caption: shown.caption, isShown: (hasWork || isOver) && !standsStill };
}
