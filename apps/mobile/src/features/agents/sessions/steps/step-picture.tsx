import {
  Bot,
  FileText,
  Globe,
  Pencil,
  Search,
  Terminal,
  Wrench,
  type X,
} from '@tamagui/lucide-icons';
import { StateRing, Swap, type RingState } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { View } from 'tamagui';

import { describe, type Step } from './step';
import type { StepAction } from './step-actions';
import { lineStart, useLineColor } from './step-title';

const pictures: Readonly<Record<StepAction, typeof X>> = {
  run: Terminal,
  edit: Pencil,
  read: FileText,
  search: Search,
  fetch: Globe,
  task: Bot,
  other: Wrench,
};

const byWeight = Object.keys(pictures) as StepAction[];
const goesOn: ReadonlySet<RingState> = new Set(['working', 'waiting']);

type Sign = Pick<ComponentProps<typeof StateRing>, 'state' | 'tone'>;
type StepSignProps = { readonly sign: Sign; readonly steps: readonly Step[] };

export function StepSign({ sign, steps }: StepSignProps) {
  const color = useLineColor();
  const actions = new Set(steps.map((step) => describe(step).action));
  const Picture = pictures[byWeight.find((action) => actions.has(action)) ?? 'other'];
  const isGoingOn = goesOn.has(sign.state);
  return (
    <View shrink={0} width={lineStart.picture}>
      <Swap at={isGoingOn ? 'live' : 'over'}>
        {isGoingOn ? (
          <StateRing {...sign} size={lineStart.picture} />
        ) : (
          <Picture size={lineStart.picture} color={color} />
        )}
      </Swap>
    </View>
  );
}

export function EntrySign({ sign }: Pick<StepSignProps, 'sign'>) {
  return (
    <View shrink={0} width={lineStart.picture}>
      {goesOn.has(sign.state) ? <StateRing {...sign} size={lineStart.picture} /> : null}
    </View>
  );
}
