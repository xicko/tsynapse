import type { UploadSource } from '../on-device/types';
import { FileNeededError } from './problems';
import type { Phase, UploadRecord } from './transfer';

export type CheckSource = {
  readonly signal: AbortSignal;
  readonly record: () => UploadRecord;
  readonly save: (change: Partial<UploadRecord>) => void;
  readonly show: (phase: Phase) => void;
};

function hash({ signal, show }: CheckSource, source: UploadSource): Promise<string> {
  const showBytes = (bytes: number) => show({ name: 'checking', bytes });
  showBytes(0);
  return source.digest({ signal, onProgress: showBytes });
}

export async function checkSameFile(options: CheckSource, source: UploadSource): Promise<void> {
  const { sha256 } = options.record();
  if (sha256 !== undefined && (await hash(options, source)) !== sha256) {
    throw new FileNeededError('That is a different file.');
  }
  options.save({ unchecked: undefined });
}

export async function knownHash(
  options: CheckSource,
  source: UploadSource | undefined,
): Promise<string> {
  const known = options.record().sha256;
  if (known !== undefined) return known;
  if (!source) throw new FileNeededError();
  const sha256 = await hash(options, source);
  options.save({ sha256 });
  return sha256;
}
