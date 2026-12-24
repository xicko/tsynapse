export type PictureFormat = 'jpeg' | 'png';

export type Drawn = {
  readonly width: number;
  readonly height: number;
  readonly save: (format: PictureFormat) => Promise<Content>;
  readonly release: () => void;
};

export type Content = {
  readonly mediaType: string | undefined;
  readonly sizeBytes: number;
  readonly draw: (longestSide: number) => Promise<Drawn>;
  readonly keep: (key: string) => Promise<void>;
  readonly discard: () => void;
};

export type Picked = { readonly name: string; readonly content: Content };

export type Sending = {
  readonly signal: AbortSignal;
  readonly onProgress: (share: number) => void;
};
