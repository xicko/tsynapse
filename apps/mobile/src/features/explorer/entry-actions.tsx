import { t } from '@lingui/core/macro';
import { Copy, Download, PackageOpen, Undo2 } from '@tamagui/lucide-icons';
import type { FoundFile, Node } from '@tsynapse/api';
import { showToast, type MenuItem } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { WideButton } from '@/components/wide-button';
import { copyText } from '@/components/copy-text';
import { downloadInBrowser } from '@/features/files/on-device/downloads';
import { useFoundFileMenu } from '@/features/files/search/use-found-file-menu';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { useExplorerOf, usePlaces } from './explorer-queries';
import type { EntryDetails } from './provider';
import { opensAsFolder, type Spot } from './spot';

type Capability = Node['capabilities'][number];

const needs: Readonly<Partial<Record<string, Capability>>> = {
  get: 'terminal',
  terminal: 'terminal',
  agent: 'agent',
};

type PartProps = { readonly onLeave: () => Promise<unknown> };

function OneAction({ action, onLeave }: PartProps & { readonly action: MenuItem }) {
  const { label, icon, blocked, run } = action;
  return (
    <WideButton
      icon={icon}
      disabled={blocked !== undefined}
      onPress={() => void onLeave().then(run)}
    >
      {label}
    </WideButton>
  );
}

type OnComputerProps = PartProps & { readonly node: Node; readonly file: FoundFile };

function OnComputer({ node, file, onLeave }: OnComputerProps) {
  const actions = useFoundFileMenu(node)(file);
  const works = ({ name }: MenuItem) => {
    if (name === 'get' && downloadInBrowser) return false;
    const needed = needs[name];
    return needed === undefined || node.capabilities.includes(needed);
  };
  return actions
    .filter((action) => works(action) && action.blocked === undefined)
    .map((action) => <OneAction key={action.name} action={action} onLeave={onLeave} />);
}

function pathOn(folder: string, name: string): string {
  const separator = folder.includes('\\') ? '\\' : '/';
  return folder.endsWith(separator) ? `${folder}${name}` : `${folder}${separator}${name}`;
}

type EntryActionsProps = {
  readonly spot: Spot;
  readonly entry: EntryDetails;
  readonly sheetId: 'entry-sheet';
  readonly onUnpack?: (() => void) | undefined;
  readonly onPutBack?: (() => void) | undefined;
};

export function EntryActions({ spot, entry, sheetId, onUnpack, onPutBack }: EntryActionsProps) {
  const query = useNodes();
  useTellMissing(query, t`computers`);
  const places = usePlaces(spot.deviceId);
  useTellMissing(places, t`places`);
  const place = places.data?.find(({ id }) => id === spot.placeId);
  const { content } = useExplorerOf(spot.deviceId);
  const { name, folder, sizeBytes, changedAt, needsPhone } = entry;
  const isFolder = opensAsFolder(entry);
  const node =
    place?.folder === undefined ? undefined : query.data?.find(({ id }) => id === spot.deviceId);
  const path = folder === undefined ? undefined : pathOn(folder, name);
  const leave = () => SheetManager.hide(sheetId);
  const save = downloadInBrowser;
  const from = content.download;
  const download = () => {
    if (!save || !from) return;
    save(from(spot));
    showToast({ title: t`Your browser downloads the file`, message: name, tone: 'info' });
  };
  return (
    <YStack gap="$2">
      {save && from && !isFolder && !needsPhone ? (
        <WideButton look="primary" icon={Download} onPress={download}>
          {t`Download`}
        </WideButton>
      ) : null}
      {onPutBack ? (
        <WideButton icon={Undo2} onPress={() => void leave().then(onPutBack)}>
          {t`Put back`}
        </WideButton>
      ) : null}
      {onUnpack ? (
        <WideButton icon={PackageOpen} onPress={() => void leave().then(onUnpack)}>
          {t`Unpack`}
        </WideButton>
      ) : null}
      {node && folder !== undefined && path !== undefined ? (
        <OnComputer
          node={node}
          file={{ name, path, folder, isFolder, sizeBytes, changedAt }}
          onLeave={leave}
        />
      ) : path === undefined ? null : (
        <WideButton
          icon={Copy}
          onPress={() => void copyText(path, t`Path`)}
        >{t`Copy the path`}</WideButton>
      )}
    </YStack>
  );
}
