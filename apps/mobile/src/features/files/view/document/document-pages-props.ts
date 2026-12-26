import type { File as HubFile } from '@tsynapse/api';

import type { FrameState } from '@/features/page-view/page-frame-props';

export type DocumentPagesProps = {
  readonly file: HubFile;
  readonly onState: (state: FrameState) => void;
  readonly onPage: (place: string) => void;
};
