import type { PagePlace } from './page-place';

export type FrameState = 'loading' | 'shown' | 'failed';

export type PageFrameProps = {
  readonly place: PagePlace;
  readonly title: string;
  readonly onOffered: (text: string) => void;
  readonly onState?: ((state: FrameState) => void) | undefined;
};
