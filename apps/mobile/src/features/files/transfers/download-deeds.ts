import { t } from '@lingui/core/macro';
import type { NativeTransfers } from 'tsynapse-native';

import { downloadStore } from '../on-device/downloads';
import type { DownloadRecord } from './transfer';

export type Outcome = { readonly text: string; readonly failed: boolean };
export type Action = (download: DownloadRecord) => Promise<Outcome | undefined>;

const failure = (text: string): Outcome => ({ text, failed: true });

const codeOf = (error: unknown) =>
  error instanceof Error && 'code' in error ? error.code : undefined;

function reasonOf(error: unknown): string | undefined {
  const code = codeOf(error);
  if (code === 'ERR_FILE_MISSING') return t`The file is no longer on this phone.`;
  if (code === 'ERR_NO_APP') return t`No app on this phone opens this file.`;
  return undefined;
}

export const openDownload: Action = async (download) => {
  try {
    await downloadStore?.open(download);
    return undefined;
  } catch (error) {
    return failure(reasonOf(error) ?? t`The file could not be opened.`);
  }
};

type OnHub = { readonly address: string; readonly viewType: string; readonly name: string };

export async function openOnHub(
  transfers: NativeTransfers,
  { address, viewType, name }: OnHub,
): Promise<Outcome | undefined> {
  try {
    await transfers.openAddress(address, viewType, name);
    return undefined;
  } catch (error) {
    return failure(
      codeOf(error) === 'ERR_NO_APP'
        ? t`No app on this phone opens this file from the hub. Download it first.`
        : t`The file could not be opened.`,
    );
  }
}

export const saveDownload: Action = async (download) => {
  try {
    const outcome = await downloadStore?.saveToFolder?.(download);
    if (outcome === 'saved') return { text: t`Saved to the folder.`, failed: false };
    if (outcome === 'exists') return failure(t`That folder already has a file with this name.`);
    return undefined;
  } catch {
    return failure(t`That folder did not take the file, or it is full.`);
  }
};

export const shareDownload: Action = async (download) => {
  try {
    await downloadStore?.share(download);
    return undefined;
  } catch (error) {
    return failure(reasonOf(error) ?? t`The file could not be shared.`);
  }
};
