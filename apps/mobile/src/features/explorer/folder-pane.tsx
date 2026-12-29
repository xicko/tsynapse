import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { QueryView } from '@/queries/query-view';

import { SelectionBar } from '@/selection/selection-bar';

import { useFolder, usePlaces } from './explorer-queries';
import { FolderBar, FolderPath } from './folder-head';
import { FolderList } from './folder-list';
import { useFolderLookStore } from './folder-look';
import { JobLine } from './job-line';
import { PasteLine } from './paste-line';
import { openAllFilesAccess } from './phone-provider';
import type { Place } from './provider';
import { here as thisPhone, type Spot } from './spot';
import { TroubleState } from './trouble-state';
import { useFolderChanges } from './use-changes';
import { useFolderChoice } from './use-folder-choice';
import { mayStillShow, placeIsGone, troubleOf, troubleOfPlace } from './troubles';

type WaysProps = {
  readonly spot: Spot;
  readonly onOpen: (spot: Spot) => void;
  readonly onUp: (spot: Spot) => void;
  readonly onPlaces?: (() => void) | undefined;
  readonly onBeside?: (() => void) | undefined;
};

type AllowProps = { readonly place: Place; readonly isHere: boolean };

function AllowHere({ place, isHere }: AllowProps) {
  if (!isHere || place.state !== 'needs_right' || !openAllFilesAccess) return null;
  const allow = openAllFilesAccess;
  return <Button look="primary" onPress={() => allow()}>{t`Allow in Android`}</Button>;
}

function useFolderHere(spot: Spot, place: Place) {
  const sort = useFolderLookStore((state) => state.sort);
  const hidden = useFolderLookStore((state) => state.hidden);
  const [typed, setTyped] = useState<string>();
  const search = useSettled((typed ?? '').trim());
  const wish = { spot, sort, hidden, search };
  const { rows, folder, hasMore } = useFolder(wish, place.state === 'ready');
  const { entries = [], total = 0, mark, canWrite = false } = folder ?? {};
  const choice = useFolderChoice({ wish, entries, total, mark, hasMore });
  const changes = useFolderChanges(spot, place, { canWrite, choice });
  return { rows, total: folder?.total, typed, setTyped, search, choice, changes };
}

type OpenPlaceProps = WaysProps & { readonly place: Place; readonly onRetry: () => void };

function OpenPlace({ place, spot, onOpen, onUp, onPlaces, onBeside, onRetry }: OpenPlaceProps) {
  const here = useFolderHere(spot, place);
  const { rows, total, typed, setTyped, search, changes } = here;
  const { selection } = here.choice;
  const view = useFolderLookStore((state) => state.view);
  const ofPlace = troubleOfPlace(place);
  const ofFolder = rows.data && mayStillShow(rows.error) ? undefined : troubleOf(rows.error);
  const trouble = ofPlace ?? ofFolder;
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
            instead={
              selection.choosing ? (
                <SelectionBar selection={selection} actions={changes.actions} />
              ) : undefined
            }
          />
        )}
      </PageColumn>
      {trouble ? (
        <TroubleState trouble={trouble} onRetry={ofPlace ? onRetry : () => void rows.refetch()}>
          <AllowHere place={place} isHere={spot.deviceId === thisPhone} />
        </TroubleState>
      ) : (
        <FolderList
          spot={spot}
          query={rows}
          search={search}
          view={view}
          selection={selection}
          changes={changes}
          onOpen={onOpen}
        />
      )}
      <JobLine deviceId={spot.deviceId} />
      <PasteLine spot={spot} mayPaste={changes.mayPaste && !trouble} />
    </YStack>
  );
}

export function FolderPane(ways: WaysProps) {
  const { spot } = ways;
  const places = usePlaces(spot.deviceId);
  return (
    <QueryView
      query={places}
      loading={t`Reading the folder…`}
      failed={t`Could not read its places`}
    >
      {(found) => {
        const place = found.find(({ id }) => id === spot.placeId);
        return place ? (
          <OpenPlace {...ways} place={place} onRetry={() => void places.refetch()} />
        ) : (
          <TroubleState trouble={placeIsGone} onRetry={() => void places.refetch()} />
        );
      }}
    </QueryView>
  );
}
