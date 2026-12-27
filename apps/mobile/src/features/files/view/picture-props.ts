export type PictureProps = {
  readonly address: string;
  readonly label: string;
  readonly fit: 'cover' | 'contain';
  readonly isShortLived?: boolean;
  readonly onFailed: () => void;
  readonly onShown?: (() => void) | undefined;
};
