import type { ChosenWidth } from '../layout-store';

export type DividedWidth = {
  readonly of: ChosenWidth;
  readonly width: number;
  readonly least: number;
  readonly most: number;
};
