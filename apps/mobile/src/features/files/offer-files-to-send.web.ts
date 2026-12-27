import { showToast } from '@tsynapse/ui';

import type { DesktopShell, FilesToSend, FileToSend } from '@/desktop/desktop-shell';

import { emptyFolder, mostCounted, mostFiles, tooMany } from './on-device/dropped-files';
import { hold } from './on-device/sources.web';
import { thumbnailOf } from './on-device/thumbnail.web';
import type { ChosenFile } from './on-device/types';
import { offerFiles } from './open-upload-sheet';

const largestDrawn = 64 * 1024 ** 2;

function chosenIn(shell: DesktopShell, file: FileToSend): ChosenFile {
  const { id, name, sizeBytes } = file;
  const mediaType = file.mediaType ?? undefined;
  const letGo = () => void shell.forgetFilesToSend([id]);
  const read = (start: number, end: number) => shell.readFileToSend(id, start, end);
  const thumbnail = async () => {
    if (!mediaType || sizeBytes > largestDrawn) return undefined;
    return thumbnailOf(new File([await read(0, sizeBytes)], name, { type: mediaType }));
  };
  return {
    name,
    folder: file.folder ?? undefined,
    mediaType,
    sizeBytes,
    keep: (transferId) => hold(transferId, { size: sizeBytes, read, thumbnail, letGo }),
    discard: letGo,
  };
}

function problemWith({ files, count, unread }: FilesToSend): string | undefined {
  if (count > mostFiles) return tooMany(count);
  if (unread !== null) return `"${unread}" could not be read.`;
  return files.length === 0 ? emptyFolder : undefined;
}

export async function offerFilesToSend(shell: DesktopShell): Promise<void> {
  try {
    const found = await shell.takeFilesToSend(mostFiles, mostCounted);
    if (!found) return;
    const files = found.files.map((file) => chosenIn(shell, file));
    offerFiles(files, problemWith(found));
  } catch {
    const message = 'Drop them into this window instead.';
    showToast({ title: 'The files could not be opened', message, tone: 'error' });
  }
}
