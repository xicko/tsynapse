export const foldsAfter = 50;
export const unfoldsAfter = 2_000;

export type Part = 'project' | 'goal' | 'loops' | 'tasks' | 'sites';
export type Hold =
  'typing' | 'finger' | 'reading further up' | 'details' | 'goal' | 'loops' | 'list of tasks';

const usualHeights: Readonly<Record<Part, number>> = {
  project: 45,
  goal: 45,
  loops: 45,
  tasks: 45,
  sites: 105,
};

const staysUntilLow: ReadonlySet<Hold> = new Set(['details', 'goal', 'loops', 'list of tasks']);

const sum = (heights: ReadonlyMap<string, number>) =>
  Array.from(heights.values()).reduce((total, height) => total + height, 0);

type Options = {
  readonly least: () => number;
  readonly onChange: (isFolded: boolean) => void;
};

export function createFoldingHead({ least, onChange }: Options) {
  const hidden = new Map<string, number>();
  const parts = new Map<Part, number>();
  const holds = new Set<Hold>();
  let conversation: number | undefined;
  let mayFold = false;
  let isLow = false;
  let isFolded = false;
  let next = false;
  let isArriving = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const lacksRoom = () => {
    const saved = sum(parts);
    if (!mayFold || conversation === undefined || saved === 0) return false;
    return conversation - sum(hidden) - (isFolded ? saved : 0) < least();
  };

  const change = (wanted: boolean) => {
    isFolded = wanted;
    onChange(wanted);
  };

  const plan = (wanted: boolean) => {
    if (wanted === next) return;
    next = wanted;
    clearTimeout(timer);
    if (wanted === isFolded) return;
    if (isArriving) change(wanted);
    else timer = setTimeout(() => change(wanted), wanted ? foldsAfter : unfoldsAfter);
  };

  const isHeld = (wanted: boolean) =>
    Array.from(holds).some((why) => !(wanted && isLow && staysUntilLow.has(why)));

  const decide = () => {
    const wanted = lacksRoom();
    plan(isHeld(wanted) ? isFolded : wanted);
  };

  return {
    arrives: (arrives: boolean) => {
      isArriving = arrives;
      if (!arrives || next === isFolded) return;
      clearTimeout(timer);
      change(next);
    },
    allow: (isAllowed: boolean) => {
      mayFold = isAllowed;
      decide();
    },
    page: (low: boolean) => {
      isLow = low;
      decide();
    },
    conversation: (height: number) => {
      conversation = height;
      decide();
    },
    part: (name: Part, height: number) => {
      parts.set(name, height);
      decide();
    },
    expect: (name: Part) => {
      if (!parts.get(name)) parts.set(name, usualHeights[name]);
      decide();
    },
    hidden: (name: string, height: number) => {
      hidden.set(name, height);
      decide();
    },
    hold: (why: Hold, holdsNow: boolean) => {
      if (holdsNow) holds.add(why);
      else holds.delete(why);
      decide();
    },
    stop: () => clearTimeout(timer),
  };
}

export type FoldingHead = ReturnType<typeof createFoldingHead>;
