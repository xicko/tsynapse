import { t } from '@lingui/core/macro';
import { Folder, X } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';

import { foldersIn, looseIn } from './bundles';
import { countOf } from './entry-text';
import { formatBytes } from './file-facts';
import { FileRow } from './file-row';
import type { ChosenFile } from './on-device/types';

const mostRows = 8;

type LeaveOutProps = { readonly name: string; readonly onPress: () => void };

function LeaveOut({ name, onPress }: LeaveOutProps) {
  return <IconButton label={t`Leave out ${name}`} icon={X} onPress={onPress} />;
}

type ChosenListProps = {
  readonly files: readonly ChosenFile[];
  readonly onRemove: (files: readonly ChosenFile[]) => void;
};

export function ChosenList({ files, onRemove }: ChosenListProps) {
  const [all, setAll] = useState(false);
  const loose = looseIn(files);
  const shown = all || loose.length <= mostRows ? loose : loose.slice(0, mostRows - 1);
  const hidden = loose.length - shown.length;
  return (
    <>
      {[...foldersIn(files)].map(([name, inside]) => {
        const size = inside.reduce((sum, { file }) => sum + file.sizeBytes, 0);
        return (
          <FileRow
            key={`folder ${name}`}
            name={name}
            icon={Folder}
            detail={`${countOf(inside.length)}, ${formatBytes(size)}`}
          >
            <LeaveOut name={name} onPress={() => onRemove(inside.map(({ file }) => file))} />
          </FileRow>
        );
      })}
      {shown.map((file, index) => (
        <FileRow
          key={`${index}-${file.name}`}
          name={file.name}
          mediaType={file.mediaType}
          detail={formatBytes(file.sizeBytes)}
        >
          <LeaveOut name={file.name} onPress={() => onRemove([file])} />
        </FileRow>
      ))}
      {hidden > 0 ? <ShowMore more={hidden} onPress={() => setAll(true)} /> : null}
    </>
  );
}
