import { requireNativeModule } from 'expo';

export type NativeDigest = {
  readonly next: (length: number) => Promise<number>;
  readonly finish: () => string;
  readonly close: () => void;
};

type DigestModule = {
  readonly FileDigest: new (uri: string) => NativeDigest;
};

export function openDigest(uri: string): NativeDigest {
  const { FileDigest } = requireNativeModule<DigestModule>('TsynapseFileDigest');
  return new FileDigest(uri);
}
