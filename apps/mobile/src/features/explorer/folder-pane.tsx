import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { QueryView } from '@/queries/query-view';

import { SelectionBar } from '@/selection/selection-bar';
import { openSheet } from '@/sheets/open-sheet';

import { useFolder, usePlaces } from './explorer-queries';
import { explorerKeys } from './keys';
import { DropInto } from './drop-into';
import { FolderBar, FolderPath } from './folder-head';
import { FolderList } from './folder-list';
import { useFolderLookStore } from './folder-look';
import { JobLine } from './job-line';
import { NotShownLine } from './not-shown-line';
import { PasteLine } from './paste-line';
import { openAllFilesAccess } from './phone-provider';
import type { Place } from './provider';
import { SendingLine } from './sending-line';
import { here as thisPhone, type Spot } from './spot';
import { TroubleState } from './trouble-state';
import { useFolderChanges } from './use-changes';
import { useFolderChoice } from './use-folder-choice';
import { useReadAfterJobs } from './use-read-after-jobs';
import { useReadWhenBack } from './use-read-when-back';
import { useUploadInto } from './use-upload-into';
import { mayStillShow, placeIsGone, stateSeen, troubleOf, troubleOfPlace } from './troubles';

type WaysProps = {
  readonly spot: Spot;
  readonly onOpen: (spot: Spot) => void;
  readonly onUp: (spot: Spot) => void;
  readonly onPlaces?: (() => void) | undefined;
  readonly onBeside?: (() => void) | undefined;
};

type ServerHelpProps = {
  readonly deviceId: string;
  readonly place: Place;
  readonly state: Place['state'];
};

function ServerHelp({ deviceId, place, state }: ServerHelpProps) {
  if (place.kind !== 'server') return null;
  if (state === 'login') {
    const open = () => void openSheet('server-sheet', { deviceId, place });
    return <Button look="primary" onPress={open}>{t`Enter the password`}</Button>;
  }
  if (state !== 'changed_key') return null;
  const compare = () => void openSheet('server-key-sheet', { deviceId, place });
  return <Button look="primary" onPress={compare}>{t`Compare the key`}</Button>;
}

type AllowProps = { readonly place: Place; readonly isHere: boolean };

function AllowHere({ place, isHere }: AllowProps) {
  if (!isHere || place.state !== 'needs_right' || !openAllFilesAccess) return null;
  const allow = openAllFilesAccess;
  return <Button look="primary" onPress={() => allow()}>{t`Allow in Android`}</Button>;
}

const mayAsk = ({ kind, state }: Place) =>
  state === 'ready' || (kind === 'server' && state !== 'login');

function usePlaceAgain(deviceId: string, { kind, state }: Place, seen: Place['state'] | undefined) {
  const queryClient = useQueryClient();
  const isOutdated = kind === 'server' && seen !== undefined && seen !== state;
  useEffect(() => {
    if (!isOutdated) return;
    void queryClient.invalidateQueries({ queryKey: explorerKeys.places(deviceId) });
  }, [isOutdated, seen, deviceId, queryClient]);
}

function useFolderHere(spot: Spot, place: Place, places: readonly Place[]) {
  const sort = useFolderLookStore((state) => state.sort);
  const hidden = useFolderLookStore((state) => state.hidden);
  const [typed, setTyped] = useState<string>();
  const search = useSettled((typed ?? '').trim());
  const wish = { spot, sort, hidden, search };
  const { rows, folder, hasMore } = useFolder(wish, mayAsk(place));
  const seen = stateSeen(rows.error, rows.data !== undefined);
  usePlaceAgain(spot.deviceId, place, seen);
  const { entries = [], total = 0, mark, archive, notShown, canWrite = false } = folder ?? {};
  const choice = useFolderChoice({ wish, entries, total, mark, hasMore });
  const changes = useFolderChanges(spot, place, { places, canWrite, archive, entries, choice });
  const state = mayAsk(place) ? (seen ?? place.state) : place.state;
  const inArchive = { archive, notShown };
  return { rows, state, inArchive, total: folder?.total, typed, setTyped, search, choice, changes };
}

type OpenPlaceProps = WaysProps & {
  readonly place: Place;
  readonly places: readonly Place[];
  readonly onRetry: () => void;
};

function OpenPlace(props: OpenPlaceProps) {
  const { place, places, spot, onOpen, onUp, onPlaces, onBeside, onRetry } = props;
  const here = useFolderHere(spot, place, places);
  const { rows, total, typed, setTyped, search, changes } = here;
  const { selection } = here.choice;
  const view = useFolderLookStore((state) => state.view);
  const upload = useUploadInto(spot, place, changes.mayPaste);
  const ofPlace = mayAsk(place) ? undefined : troubleOfPlace(place);
  const ofFolder = rows.data && mayStillShow(rows.error) ? undefined : troubleOf(rows.error);
  const trouble = ofPlace ?? ofFolder;
  const retry = ofPlace && place.kind !== 'server' ? onRetry : () => void rows.refetch();
  return (
    <YStack flex={1} minW={0}>
      <PageColumn kind="list" pt="$1" {...(view === 'grid' ? { maxW: '100%' } : {})}>
        <FolderPath place={place} spot={spot} onUp={onUp} onPlaces={onPlaces} />
        {trouble ? null : (
          <FolderBar
            total={total}
            typed={typed}
            onType={setTyped}
            onBeside={onBeside}
            onNewFolder={changes.makeFolder}
            onUpload={upload}
            onUnpack={changes.unpackAll}
            onLastChanges={changes.openLast}
            instead={
              selection.choosing ? (
                <SelectionBar
                  selection={selection}
                  actions={changes.actions}
                  more={changes.packing}
                />
              ) : undefined
            }
          />
        )}
      </PageColumn>
      {trouble ? (
        <TroubleState trouble={trouble} onRetry={retry}>
          <ServerHelp deviceId={spot.deviceId} place={place} state={here.state} />
          <AllowHere place={place} isHere={spot.deviceId === thisPhone} />
        </TroubleState>
      ) : (
        <DropInto onFiles={upload}>
          <FolderList
            spot={spot}
            query={rows}
            search={search}
            archive={here.inArchive.archive}
            view={view}
            selection={selection}
            changes={changes}
            onOpen={onOpen}
          />
        </DropInto>
      )}
      {trouble ? null : <NotShownLine notShown={here.inArchive.notShown} />}
      <SendingLine deviceId={spot.deviceId} />
      <JobLine deviceId={spot.deviceId} folder={`${spot.placeId}/${spot.path}`} />
      <PasteLine
        spot={spot}
        mayPaste={changes.mayPaste && !trouble}
        isServer={place.kind === 'server'}
      />
    </YStack>
  );
}

export function FolderPane(ways: WaysProps) {
  const { spot } = ways;
  const places = usePlaces(spot.deviceId);
  useReadWhenBack(spot.deviceId);
  useReadAfterJobs(spot.deviceId);
  return (
    <QueryView
      query={places}
      loading={t`Reading the folder…`}
      failed={t`Could not read its places`}
    >
      {(found) => {
        const place = found.find(({ id }) => id === spot.placeId);
        return place ? (
          <OpenPlace {...ways} place={place} places={found} onRetry={() => void places.refetch()} />
        ) : (
          <TroubleState trouble={placeIsGone} onRetry={() => void places.refetch()} />
        );
      }}
    </QueryView>
  );
}
