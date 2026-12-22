export type Remedy = 'continue' | 'restart' | 'choose' | 'none';

export type Stop = {
  readonly problem: string;
  readonly remedy: Remedy;
};

type CommonRecord = {
  readonly id: string;
  readonly hubUrl: string;
  readonly name: string;
  readonly sizeBytes: number;
  readonly doneBytes: number;
  readonly startedAt: number;
  readonly paused: boolean;
  readonly stop?: Stop | undefined;
};

export type UploadRecord = CommonRecord & {
  readonly kind: 'upload';
  readonly mediaType?: string | undefined;
  readonly keepSeconds?: number | undefined;
  readonly sha256?: string | undefined;
  readonly uploadId?: string | undefined;
  readonly discardedAt?: string | undefined;
  readonly unchecked?: boolean | undefined;
};

export type DownloadRecord = CommonRecord & {
  readonly kind: 'download';
  readonly fileId: string;
  readonly mediaType: string;
  readonly sha256: string;
  readonly finished: boolean;
};

export type TransferRecord = UploadRecord | DownloadRecord;

export type Phase =
  | { readonly name: 'queued' }
  | { readonly name: 'checking'; readonly bytes: number }
  | { readonly name: 'moving' }
  | { readonly name: 'waiting' }
  | { readonly name: 'paused' }
  | { readonly name: 'needs-file'; readonly problem?: string | undefined }
  | ({ readonly name: 'stopped' } & Stop)
  | { readonly name: 'finished' };

export type Transfer = {
  readonly record: TransferRecord;
  readonly phase: Phase;
};

const runningPhases: ReadonlySet<Phase['name']> = new Set([
  'queued',
  'checking',
  'moving',
  'waiting',
]);

export function isRunning({ phase }: Transfer): boolean {
  return runningPhases.has(phase.name);
}
