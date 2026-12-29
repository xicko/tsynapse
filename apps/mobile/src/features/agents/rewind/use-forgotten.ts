import type { AgentSession } from '@tsynapse/api';
import { useShallow } from 'zustand/react/shallow';

import type { TimelineRow } from '../sessions/timeline-rows';
import { useUnfoldedStore } from '../text/unfolded-store';

import { foldForgotten, foldId, type Part } from './forgotten';

export function useForgotten(
  { id, rewound = [] }: AgentSession,
  rows: readonly TimelineRow[],
  sought: number | undefined,
) {
  const toggled = useUnfoldedStore(
    useShallow(({ unfolded }) =>
      rewound.filter((part) => unfolded.has(foldId(id, part))).map(({ from }) => from),
    ),
  );
  const toggle = useUnfoldedStore((store) => store.toggle);
  const isSought = ({ from, through }: Part) =>
    sought !== undefined && from <= sought && sought <= through;
  const isOpen = (part: Part) => toggled.includes(part.from) !== isSought(part);
  return {
    rows: foldForgotten(rows, rewound, isOpen),
    toggle: (part: Part) => toggle(foldId(id, part)),
  };
}
