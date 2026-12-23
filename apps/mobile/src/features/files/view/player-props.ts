export type PlayerProps = {
  readonly address: string;
  readonly kind: 'video' | 'sound';
  readonly height: number;
  readonly onFailed: () => void;
};
