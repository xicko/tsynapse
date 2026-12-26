import { beat, beatsUntilChange, cellAt } from './sprite-sheet';

type Playing = {
  readonly cells: readonly number[];
  readonly start: number;
  readonly show: (cell: number) => void;
};

const neverEarly = 2;
const playing = new Set<Playing>();
let timer: ReturnType<typeof setTimeout> | undefined;

function turn(): void {
  clearTimeout(timer);
  if (document.hidden) return;
  const now = performance.now();
  const beats = Math.floor(now / beat);
  let ahead = Infinity;
  for (const { cells, start, show } of playing) {
    show(cellAt(cells, beats + start));
    ahead = Math.min(ahead, beatsUntilChange(cells, beats + start));
  }
  if (ahead < Infinity) timer = setTimeout(turn, (beats + ahead) * beat - now + neverEarly);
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
