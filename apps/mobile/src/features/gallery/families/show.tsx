import type { Family } from '../specimen';

import { avatar, keys, line, link, progressRing, waiting } from './show-in-line';
import {
  accordion,
  firstRows,
  fold,
  showMore,
  skeleton,
  skeletonCard,
  skeletonRows,
} from './show-in-rows';

export const show: Family = {
  title: 'Showing',
  folder: 'show',
  specimens: [
    avatar,
    line,
    waiting,
    progressRing,
    keys,
    link,
    skeleton,
    skeletonRows,
    skeletonCard,
    fold,
    accordion,
    showMore,
    firstRows,
  ],
};
