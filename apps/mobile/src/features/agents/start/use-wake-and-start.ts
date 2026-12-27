import { plural, t } from '@lingui/core/macro';
import { useWakeThen, type Waking } from '@/features/devices/waking/use-wake-then';
import { captionOf } from '@/features/devices/waking/wake-then-button';

import type { Choices } from './choices';
import type { StartOption } from './start-options';

type StartWish = {
  readonly options: readonly StartOption[];
  readonly choices: Choices;
  readonly asked: readonly unknown[];
  readonly here: boolean;
  readonly hindrance: string | undefined;
  readonly go: () => void;
};

type WakingToStart = Waking & { readonly needed: boolean };

export function useWakeAndStart(wish: StartWish): WakingToStart {
  const { options, choices, asked, here, hindrance, go } = wish;
  const chosen = options.filter(({ node }) => (choices[node.id]?.directories.length ?? 0) > 0);
  const asleep = chosen.filter(({ sleeps }) => sleeps).map(({ node }) => node.id);
  const count = chosen.length;
  const waking = useWakeThen({
    computers: asleep,
    isReady: (id) =>
      chosen.some(
        ({ node, obstacle, agents }) =>
          node.id === id && !obstacle && agents.some(({ name }) => name === choices[id]?.provider),
      ),
    about: JSON.stringify([asked, choices]),
    here,
    then: count > 1 ? t`Then the agents start by themselves.` : t`Then the agent starts by itself.`,
    missing: t`The agent that you chose does not answer there.`,
    hindrance,
    go,
  });
  return { ...waking, needed: asleep.length > 0 };
}

export function startCaption(waking: WakingToStart, count: number): string {
  const agents = Math.max(count, 1);
  if (!waking.needed && !waking.waiting) {
    return plural(agents, { one: 'Start', other: 'Start # agents' });
  }
  return captionOf(
    waking,
    plural(agents, { one: 'Wake and start', other: 'Wake and start # agents' }),
    plural(agents, { one: 'Start when it is on', other: 'Start # agents when it is on' }),
  );
}
