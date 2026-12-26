import type { PagePlace } from './page-place';

export type PageFrameProps = {
  readonly place: PagePlace;
  readonly title: string;
  readonly onOffered: (text: string) => void;
};
