import { t } from '@lingui/core/macro';
import { FileArchive, PackageOpen } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { safeFileName } from '../files/on-device/safe-file-name';

import { nameOfPlace } from './place-words';
import type { Entry, Place } from './provider';
import { partsOf, type Spot } from './spot';
import type { ChosenOnes } from './use-removal';
import { useStartJob } from './use-start-job';

const ending = '.zip';

type OnThem = (work: (ones: ChosenOnes) => Promise<boolean>) => () => void;

const isZip = ({ name, kind }: Entry) => kind === 'file' && name.toLowerCase().endsWith(ending);

export function usePacking(spot: Spot, place: Place, mayWrite: boolean) {
  const start = useStartJob(spot.deviceId);
  const folderName = partsOf(spot.path).at(-1) ?? nameOfPlace(place);
  const nameFor = (name: string | undefined) => `${name ?? safeFileName(folderName)}${ending}`;

  return (entries: readonly Entry[], onThem: OnThem): readonly MenuItem[] => {
    if (!mayWrite) return [];
    const mayPack = place.can.includes('zip');
    const mayUnpack = (entry: Entry) => entry.isArchive ?? (mayPack && isZip(entry));
    const pack = {
      name: 'zip',
      label: t`Make a zip`,
      icon: FileArchive,
      run: onThem(({ wanted, name }) =>
        start({ kind: 'zip', ...wanted, to: spot, name: nameFor(name) }),
      ),
    };
    const unpack = {
      name: 'unzip',
      label: t`Unpack`,
      icon: PackageOpen,
      run: onThem(({ wanted }) => start({ kind: 'unzip', ...wanted, to: spot })),
    };
    return [
      ...(entries.length > 0 && entries.every(mayUnpack) ? [unpack] : []),
      ...(mayPack ? [pack] : []),
    ];
  };
}
