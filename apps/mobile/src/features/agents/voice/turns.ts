import { toldElsewhere } from '@/hub/let-pass';

let queue: Promise<unknown> = Promise.resolve();

export function takeTurn<Result>(work: () => Promise<Result>): Promise<Result> {
  const turn = queue.then(work, work);
  queue = turn;
  return turn;
}

export async function whenNoneWaits(): Promise<void> {
  let last: Promise<unknown>;
  do {
    last = queue;
    await last.catch(toldElsewhere);
  } while (last !== queue);
}
