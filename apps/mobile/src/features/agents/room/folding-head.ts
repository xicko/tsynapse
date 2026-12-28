export const foldsAfter = 50;
export const unfoldsAfter = 1_000;

export type Part = 'project' | 'tasks' | 'sites';
export type Hold = 'typing' | 'finger' | 'reading further up' | 'details' | 'list of tasks';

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
  let isFolded = false;
  let next = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const lacksRoom = () => {
    const saved = sum(parts);
    if (!mayFold || conversation === undefined || saved === 0) return false;
    return conversation - sum(hidden) - (isFolded ? saved : 0) < least();
  };

  const plan = (wanted: boolean) => {
    if (wanted === next) return;
    next = wanted;
    clearTimeout(timer);
    if (wanted === isFolded) return;
    timer = setTimeout(
      () => {
        isFolded = wanted;
        onChange(wanted);
      },
      wanted ? foldsAfter : unfoldsAfter,
    );
  };

  const decide = () => plan(holds.size > 0 ? isFolded : lacksRoom());

  return {
    allow: (isAllowed: boolean) => {
      mayFold = isAllowed;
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
    hidden: (name: string, height: number) => {
      hidden.set(name, height);
      decide();
    },
    hold: (why: Hold, isHeld: boolean) => {
      if (isHeld) holds.add(why);
      else holds.delete(why);
      decide();
    },
    stop: () => clearTimeout(timer),
  };
}

export type FoldingHead = ReturnType<typeof createFoldingHead>;
