import { beat, beatsUntilChange, cellAt } from './sprite-sheet';

type Playing = {
  readonly cells: readonly number[];
  readonly offset: number;
  readonly show: (cell: number) => void;
};

const playing = new Set<Playing>();
let timer: ReturnType<typeof setTimeout> | undefined;

export function beatsNow(): number {
  return Math.floor(performance.now() / beat);
}

function turn(): void {
  clearTimeout(timer);
  if (document.hidden) return;
  const beats = beatsNow();
  let ahead = Infinity;
  for (const { cells, offset, show } of playing) {
    show(cellAt(cells, beats + offset));
    ahead = Math.min(ahead, beatsUntilChange(cells, beats + offset));
  }
  if (ahead < Infinity) timer = setTimeout(turn, (beats + ahead) * beat - performance.now());
}

export function play(sprite: Playing): () => void {
  if (playing.size === 0) document.addEventListener('visibilitychange', turn);
  playing.add(sprite);
  turn();
  return () => {
    playing.delete(sprite);
    if (playing.size > 0) return;
    clearTimeout(timer);
    document.removeEventListener('visibilitychange', turn);
  };
}
