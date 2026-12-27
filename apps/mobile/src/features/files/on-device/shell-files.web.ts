import { t } from '@lingui/core/macro';

import type { DesktopShell, FilesToSend, FileToSend, KindOfChoice } from '@/desktop/desktop-shell';

import { throwIfAborted } from './aborted';
import type { Content } from './digest.web';
import { emptyFolder, mostCounted, mostFiles, tooMany } from './dropped-files';
import { hold } from './held-sources.web';
import { thumbnailOf } from './thumbnail.web';
import type { ChosenFile, ChosenFolder, HandOver } from './types';

const largestDrawn = 64 * 1024 ** 2;
const pieceBytes = 4 * 1024 ** 2;

function handOverOf(shell: DesktopShell, file: number): HandOver {
  return async (wish, { signal, onProgress }) => {
    const stop = () => void shell.stopDelivery(wish.id);
    signal.addEventListener('abort', stop);
    try {
      return await shell.deliverFile(file, wish, onProgress);
    } finally {
      signal.removeEventListener('abort', stop);
    }
  };
}

export function handOverCopyOf(shell: DesktopShell, { size, read }: Content): HandOver {
  return async (wish, { signal, onProgress }) => {
    const copy = await shell.beginCopy(size);
    if (copy === null) throw new Error('This computer has too little room for a copy.');
    try {
      for (let start = 0; start === 0 || start < size; start += pieceBytes) {
        const end = Math.min(start + pieceBytes, size);
        await shell.addToCopy(copy, await read(start, end));
        throwIfAborted(signal);
        onProgress({ step: 'reading', doneBytes: end, uploadId: null });
      }
      return await handOverOf(shell, copy)(wish, {
        signal,
        onProgress: (progress) => {
          if (progress.step !== 'reading') onProgress(progress);
        },
      });
    } finally {
      void shell.forgetFilesToSend([copy]);
    }
  };
}

function chosenIn(shell: DesktopShell, file: FileToSend): ChosenFile {
  const { id, name, sizeBytes } = file;
  const mediaType = file.mediaType ?? undefined;
  const letGo = () => void shell.forgetFilesToSend([id]);
  const read = (start: number, end: number) => shell.readFileToSend(id, start, end);
  const thumbnail = async () => {
    if (!mediaType || sizeBytes > largestDrawn) return undefined;
    return thumbnailOf(new File([await read(0, sizeBytes)], name, { type: mediaType }));
  };
  const content = { size: sizeBytes, read, thumbnail, letGo, handOver: handOverOf(shell, id) };
  return {
    name,
    folder: file.folder ?? undefined,
    mediaType,
    sizeBytes,
    canBeFetched: true,
    keep: (transferId) => hold(transferId, content),
    discard: letGo,
  };
}

function problemWith({ files, count, unread }: FilesToSend, most: number): string | undefined {
  if (count > most) return tooMany(count);
  if (unread !== null) return t`"${unread}" could not be read.`;
  return files.length === 0 ? emptyFolder : undefined;
}

function chosenFrom(shell: DesktopShell, found: FilesToSend, most: number): ChosenFolder {
  return {
    files: found.files.map((file) => chosenIn(shell, file)),
    problem: problemWith(found, most),
  };
}

export async function takeFromShell(shell: DesktopShell): Promise<ChosenFolder | undefined> {
  const found = await shell.takeFilesToSend(mostFiles, mostCounted);
  return found ? chosenFrom(shell, found, mostFiles) : undefined;
}

export async function chooseInShell(
  shell: DesktopShell,
  kind: KindOfChoice,
): Promise<ChosenFolder> {
  const most = kind === 'folder' ? mostFiles : mostCounted;
  const found = await shell.chooseFilesToSend(kind, most, mostCounted);
  return found ? chosenFrom(shell, found, most) : { files: [] };
}
