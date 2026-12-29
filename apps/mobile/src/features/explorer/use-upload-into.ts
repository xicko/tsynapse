import { openSheet } from '@/sheets/open-sheet';

import type { ChosenFile } from '../files/on-device/types';
import { useRecipients } from '../files/use-recipients';

import { useExplorerOf } from './explorer-queries';
import { nameOfPlace } from './place-words';
import type { Place } from './provider';
import { partsOf, type Spot } from './spot';

export type UploadInto = (files?: readonly ChosenFile[]) => void;

export function useUploadInto(spot: Spot, place: Place, mayPut: boolean): UploadInto | undefined {
  const { expectFiles } = useExplorerOf(spot.deviceId);
  const isRecipient = useRecipients().some(({ id }) => id === spot.deviceId);
  if (!mayPut || !expectFiles || !isRecipient) return undefined;
  const folderName = partsOf(spot.path).at(-1) ?? nameOfPlace(place);
  return (files = []) => void openSheet('upload-into-sheet', { into: spot, folderName, files });
}
