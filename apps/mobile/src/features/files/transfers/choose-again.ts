import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { chooseFiles, chooseFolder } from '../on-device/sources';
import type { ChosenFile } from '../on-device/types';
import type { TransferEngine } from './engine';
import type { SentGroup, Transfer } from './transfer';

export function comesFromFolder(group: SentGroup, transfers: readonly Transfer[]): boolean {
  if (!chooseFolder) return false;
  return group.fromFolder ?? transfers.some(({ record }) => record.folder !== undefined);
}

const insideOf = (folder: string) => folder.split('/').slice(1).join('/');

function isSame({ record }: Transfer, file: ChosenFile): boolean {
  if (file.name !== record.name || file.sizeBytes !== record.sizeBytes) return false;
  return file.folder === undefined || insideOf(file.folder) === (record.folder ?? '');
}

async function chooseForGroup(
  engine: TransferEngine,
  transfers: readonly Transfer[],
  group: SentGroup,
): Promise<void> {
  const chosen =
    comesFromFolder(group, transfers) && chooseFolder
      ? (await chooseFolder()).files
      : await chooseFiles({ multiple: true });
  const left = new Set(chosen);
  const found = transfers.flatMap((transfer) => {
    const file = [...left].find((one) => isSame(transfer, one));
    if (!file) return [];
    left.delete(file);
    return [{ transferId: transfer.record.id, file }];
  });
  for (const file of left) file.discard();
  if (chosen.length > 0 && found.length === 0) {
    const message = t`None of them belongs to "${{ name: group.name }}".`;
    showToast({ title: t`Those are other files`, message, tone: 'error' });
  }
  await Promise.all(found.map(({ transferId, file }) => engine.choose(transferId, file)));
}

async function chooseOne(engine: TransferEngine, { record }: Transfer): Promise<void> {
  const [file] = await chooseFiles({ multiple: false });
  if (file) await engine.choose(record.id, file);
}

export async function chooseAgain(
  engine: TransferEngine,
  transfers: readonly Transfer[],
  group: SentGroup | undefined,
): Promise<void> {
  const [first] = transfers;
  if (!first) return;
  try {
    await (group ? chooseForGroup(engine, transfers, group) : chooseOne(engine, first));
  } catch {
    const message = group?.name ?? first.record.name;
    showToast({ title: t`This could not be opened`, message, tone: 'error' });
  }
}
