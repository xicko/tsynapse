import type { CameraQuality } from '@tsynapse/api';

import type { Ladder, Quality } from '@/features/remote/screen/quality';

const bitsInByte = 8;

const step = (longestSide: number, framesPerSecond: number, bytesPerSecond: number): Quality => ({
  longestSide,
  framesPerSecond,
  bitRate: bytesPerSecond * bitsInByte,
});

export const cameraLadder: Ladder = {
  first: 2,
  levels: [
    step(320, 5, 50_000),
    step(480, 8, 150_000),
    step(640, 10, 300_000),
    step(960, 10, 500_000),
    step(1280, 10, 800_000),
    step(1920, 10, 1_400_000),
  ],
};

export const cameraQuality = ({ bitRate, ...rest }: Quality): CameraQuality => ({
  ...rest,
  bytesPerSecond: Math.round(bitRate / bitsInByte),
});
