import { Platform } from 'react-native';

import { scale } from './scale';

const touched = Platform.OS === 'web' ? scale.size.true : scale.size[8];

const around = (height: number) => (touched - height) / 2;

const forFingers = { height: 40, letters: 14, icon: 17, stepLetters: 14.5, answerLetters: 15 };
const forAMouse = { height: 30, letters: 13, icon: 16, stepLetters: 13.5, answerLetters: 13.5 };

export type QuietSizes = typeof forFingers & {
  readonly around: number;
  readonly touched: number;
  readonly round: number;
};

const complete = (sizes: typeof forFingers): QuietSizes => ({
  ...sizes,
  around: around(sizes.height),
  touched,
  round: 7,
});

export const quietSizes = {
  fingers: complete(forFingers),
  mouse: complete(forAMouse),
} as const;
