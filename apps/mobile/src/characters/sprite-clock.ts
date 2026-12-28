import { awayAfter, onSign } from '@/reading/signs-of-somebody';

import { beat, beatsUntilChange, cellAt } from './sprite-sheet';

type Playing = {
  readonly cells: readonly number[];
  readonly phase: number;
  readonly show: (cell: number) => void;
};

const neverEarly = 2;
const playing = new Set<Playing>();
let timer: ReturnType<typeof setTimeout> | undefined;
let lastSign = 0;
let isResting = false;
let stopListening = () => {};

function rest(): void {
  isResting = true;
  for (const { cells, show } of playing) show(cells[0] ?? 0);
}

function turn(): void {
  clearTimeout(timer);
  if (document.hidden) return;
  const now = performance.now();
  if (now - lastSign >= awayAfter) {
    rest();
    return;
  }
  const beats = Math.floor(now / beat);
  let ahead = Infinity;
  for (const { cells, phase, show } of playing) {
    show(cellAt(cells, beats + phase));
    ahead = Math.min(ahead, beatsUntilChange(cells, beats + phase));
  }
  if (ahead < Infinity) timer = setTimeout(turn, (beats + ahead) * beat - now + neverEarly);
}

function noticeSomebody(): void {
  lastSign = performance.now();
  if (!isResting) return;
  isResting = false;
  turn();
}

function comeBack(): void {
  lastSign = performance.now();
  isResting = false;
  turn();
}

function begin(): void {
  comeBack();
  document.addEventListener('visibilitychange', comeBack);
  stopListening = onSign(noticeSomebody);
}

export function play(sprite: Playing): () => void {
  if (playing.size === 0) begin();
  playing.add(sprite);
  turn();
  return () => {
    playing.delete(sprite);
    if (playing.size > 0) return;
    clearTimeout(timer);
    document.removeEventListener('visibilitychange', comeBack);
    stopListening();
  };
}
