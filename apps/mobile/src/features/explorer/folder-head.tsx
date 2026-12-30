import { plural, t } from '@lingui/core/macro';
import {
  ArrowDownUp,
  Columns2,
  EyeOff,
  FolderPlus,
  History,
  LayoutGrid,
  List,
  PackageOpen,
  Plus,
  Search,
  Upload,
} from '@tamagui/lucide-icons';
import {
  Button,
  IconButton,
  Reveal,
  SearchField,
  showMenu,
  Swap,
  type MenuItem,
} from '@tsynapse/ui';
import { Breadcrumb } from '@tsynapse/ui/content/breadcrumb';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { useNewKey } from '@/keyboard/use-new-key';
import { useHasDetails } from '@/navigation/layout-store';

import { useFolderLookStore } from './folder-look';
import { nameOfPlace } from './place-words';
import type { EntryOrder, Place } from './provider';
import { partsOf, type Spot } from './spot';

const orders = [
  { name: 'name', label: t`Name` },
  { name: 'changed', label: t`Newest first` },
  { name: 'size', label: t`Largest first` },
  { name: 'kind', label: t`Kind` },
] as const satisfies readonly { readonly name: EntryOrder; readonly label: string }[];

type PathProps = {
  readonly place: Place;
  readonly spot: Spot;
  readonly onUp: (spot: Spot) => void;
  readonly onPlaces: (() => void) | undefined;
};

export function FolderPath({ place, spot, onUp, onPlaces }: PathProps) {
  const parts = partsOf(spot.path);
  const placeName = nameOfPlace(place);
  const above = [
    ...(parts.length > 0 ? [{ name: placeName, path: '' }] : []),
    ...parts
      .slice(0, -1)
      .map((name, index) => ({ name, path: parts.slice(0, index + 1).join('/') })),
  ].map(({ name, path }) => ({ key: path, name, onPress: () => onUp({ ...spot, path }) }));
  const steps = onPlaces ? [{ key: '..', name: t`Places`, onPress: onPlaces }, ...above] : above;
  return <Breadcrumb label={t`Path`} steps={steps} here={parts.at(-1) ?? placeName} />;
}

type FolderBarProps = {
  readonly total: number | undefined;
  readonly typed: string | undefined;
  readonly onType: (typed: string | undefined) => void;
  readonly onBeside: (() => void) | undefined;
  readonly onNewFolder: (() => void) | undefined;
  readonly onUpload: (() => void) | undefined;
  readonly onUnpack: (() => void) | undefined;
  readonly onLastChanges: (() => void) | undefined;
  readonly instead: ReactNode;
};

type AddProps = Pick<FolderBarProps, 'onNewFolder' | 'onUpload'>;

const nothing = () => undefined;

function AddButton({ onNewFolder, onUpload }: AddProps) {
  useNewKey(onNewFolder ?? nothing, onNewFolder !== undefined);
  if (!onNewFolder) return null;
  const folder = { name: 'folder', label: t`New folder`, icon: FolderPlus, run: onNewFolder };
  if (!onUpload) return <IconButton label={folder.label} icon={FolderPlus} onPress={onNewFolder} />;
  const files = { name: 'files', label: t`Upload files`, icon: Upload, run: onUpload };
  return (
    <IconButton
      label={t`Add`}
      icon={Plus}
      aria-haspopup="menu"
      onPress={(pressed) => showMenu(t`Add`, [files, folder], pressed)}
    />
  );
}

function UnpackButton({ onUnpack }: Pick<FolderBarProps, 'onUnpack'>) {
  const isWide = useHasDetails();
  if (!onUnpack) return null;
  const label = t`Unpack all`;
  if (!isWide) return <IconButton label={label} icon={PackageOpen} onPress={onUnpack} />;
  return (
    <Button look="ghost" px="$2" icon={PackageOpen} onPress={onUnpack}>
      {label}
    </Button>
  );
}

export function FolderBar({
  total,
  typed,
  onType,
  onBeside,
  onNewFolder,
  onUpload,
  onUnpack,
  onLastChanges,
  instead,
}: FolderBarProps) {
  const sort = useFolderLookStore((state) => state.sort);
  const view = useFolderLookStore((state) => state.view);
  const hidden = useFolderLookStore((state) => state.hidden);
  const change = useFolderLookStore((state) => state.change);
  const chosen = orders.find(({ name }) => name === sort) ?? orders[0];
  const searches = typed !== undefined;
  const choices: readonly MenuItem[] = [
    ...orders.map(({ name, label }) => ({
      name,
      label,
      chosen: name === sort,
      run: () => change({ sort: name }),
    })),
    {
      name: 'hidden',
      label: hidden ? t`Hide hidden files` : t`Show hidden files`,
      icon: EyeOff,
      part: t`Hidden files`,
      run: () => change({ hidden: !hidden }),
    },
    ...(onLastChanges
      ? [
          {
            name: 'last-changes',
            label: t`Last changes`,
            icon: History,
            part: t`Copied, moved, deleted`,
            run: onLastChanges,
          },
        ]
      : []),
  ];
  return (
    <YStack>
      <Swap quick at={instead ? 'instead' : 'look'}>
        {instead ?? (
          <XStack items="center" gap="$1">
            <Button
              look="ghost"
              px="$2"
              shrink={1}
              icon={ArrowDownUp}
              aria-haspopup="menu"
              aria-label={t`Sorted by ${chosen.label}. Change`}
              onPress={(pressed) => showMenu(t`Sort by`, choices, pressed)}
            >
              {total
                ? [chosen.label, plural(total, { one: '# item', other: '# items' })].join(' · ')
                : chosen.label}
            </Button>
            <XStack grow={1} shrink={0} justify="flex-end">
              <IconButton
                label={searches ? t`Close the search` : t`Search in this folder`}
                icon={Search}
                look={searches ? 'selected' : 'ghost'}
                aria-pressed={searches}
                onPress={() => onType(searches ? undefined : '')}
              />
              <IconButton
                label={view === 'list' ? t`Show as pictures` : t`Show as a list`}
                icon={view === 'list' ? LayoutGrid : List}
                onPress={() => change({ view: view === 'list' ? 'grid' : 'list' })}
              />
              <AddButton onNewFolder={onNewFolder} onUpload={onUpload} />
              <UnpackButton onUnpack={onUnpack} />
              {onBeside ? (
                <IconButton label={t`Show a second folder`} icon={Columns2} onPress={onBeside} />
              ) : null}
            </XStack>
          </XStack>
        )}
      </Swap>
      <Reveal open={searches}>
        <XStack py="$2">
          <SearchField
            autoFocus
            label={t`Search in this folder`}
            value={typed ?? ''}
            onChange={onType}
          />
        </XStack>
      </Reveal>
    </YStack>
  );
}
