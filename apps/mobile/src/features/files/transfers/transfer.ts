export type Remedy = 'continue' | 'restart' | 'choose' | 'none';

export type Stop = {
  readonly problem: string;
  readonly remedy: Remedy;
};

export type SentGroup = {
  readonly key: string;
  readonly name: string;
  readonly count: number;
  readonly sizeBytes: number;
  readonly fromFolder?: boolean | undefined;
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
  readonly group?: SentGroup | undefined;
  readonly folder?: string | undefined;
};

export type Recipient = {
  readonly id: string;
  readonly name: string;
  readonly way?: 'hub' | undefined;
  readonly fetchesStraight?: boolean | undefined;
};

export type UploadRecord = CommonRecord & {
  readonly kind: 'upload';
  readonly mediaType?: string | undefined;
  readonly keepSeconds?: number | undefined;
  readonly sha256?: string | undefined;
  readonly uploadId?: string | undefined;
  readonly discardedAt?: string | undefined;
  readonly unchecked?: boolean | undefined;
  readonly idempotencyKey?: string | undefined;
  readonly cancelled?: boolean | undefined;
  readonly recipientId?: string | undefined;
  readonly recipientName?: string | undefined;
  readonly directKey?: string | undefined;
  readonly fetchesStraight?: boolean | undefined;
  readonly arrived?: boolean | undefined;
  readonly way?: 'direct' | 'hub' | undefined;
  readonly triedDirectly?: boolean | undefined;
};

export type DownloadRecord = CommonRecord & {
  readonly kind: 'download';
  readonly fileId: string;
  readonly mediaType: string;
  readonly sha256: string;
  readonly finished: boolean;
  readonly way?: 'direct' | 'hub' | undefined;
  readonly savedUri?: string | undefined;
  readonly savedIn?: string | undefined;
};

export type TransferRecord = UploadRecord | DownloadRecord;

export type Phase =
  | { readonly name: 'queued' }
  | { readonly name: 'checking'; readonly bytes: number }
  | { readonly name: 'connecting' }
  | { readonly name: 'moving'; readonly bytesPerSecond?: number | undefined }
  | { readonly name: 'waiting' }
  | { readonly name: 'waiting-for-wifi' }
  | { readonly name: 'paused'; readonly reason?: string | undefined }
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
  'connecting',
  'moving',
  'waiting',
  'waiting-for-wifi',
]);

export function newId(kind: 'upload' | 'request' | 'note' | 'group' | 'voice'): string {
  const random = Math.random().toString(36).slice(2, 10);
  return `${kind}-${Date.now().toString(36)}-${random}`;
}

export function mayBeOnHub({ uploadId, idempotencyKey }: UploadRecord): boolean {
  return (uploadId ?? idempotencyKey) !== undefined;
}

export function mayHaveArrived(record: UploadRecord): boolean {
  return mayBeOnHub(record) || record.directKey !== undefined;
}

export function isSent({ record, phase }: Transfer): boolean {
  return record.kind === 'upload' && phase.name === 'finished';
}

export function isSaved({ record, phase }: Transfer): boolean {
  return record.kind === 'download' && phase.name === 'finished' && record.savedUri !== undefined;
}

export function mayTakeTheHub({ record, phase }: Transfer): boolean {
  if (record.kind !== 'upload' || record.way !== 'direct') return false;
  return phase.name === 'waiting' || phase.name === 'connecting';
}

export function isRunning({ phase }: Transfer): boolean {
  return runningPhases.has(phase.name);
}

export function hasProblem({ phase }: Transfer): boolean {
  return phase.name === 'stopped' || phase.name === 'needs-file';
}
