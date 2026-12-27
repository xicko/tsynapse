export type QuietScene = 'fallsAsleep' | 'looksAround' | 'liesFlat';

type Moment = { readonly cell: number; readonly beats: number };

const [sits, blinks, tailLeft, tailRight] = [0, 1, 2, 3];
const [asleep, turns, settles] = [8, 10, 11];
const [yawns, flat, looksUp] = [15, 19, 20];

const hold = (cell: number, beats: number): Moment => ({ cell, beats });

export const quietScenes: Readonly<Record<QuietScene, readonly Moment[]>> = {
  fallsAsleep: [
    hold(sits, 6),
    hold(yawns, 5),
    hold(blinks, 3),
    hold(turns, 3),
    hold(settles, 2),
    hold(asleep, 0),
  ],
  looksAround: [
    hold(sits, 6),
    hold(looksUp, 9),
    hold(sits, 5),
    hold(tailLeft, 2),
    hold(tailRight, 2),
    hold(tailLeft, 2),
    hold(tailRight, 2),
    hold(sits, 4),
    hold(blinks, 1),
    hold(sits, 0),
  ],
  liesFlat: [hold(flat, 0)],
};
