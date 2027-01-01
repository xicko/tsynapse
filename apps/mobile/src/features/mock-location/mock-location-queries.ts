import { t } from '@lingui/core/macro';
import type { Api, Device, MapPlace, MockLocation, MockLocationNote } from '@tsynapse/api';
import {
  keepPreviousData,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';

import { problemOf } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap, type Answer } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { drawOn, type Draft } from './draft-store';
import { mapKeys, mockLocationKeys } from './keys';
import type { Movement } from './movement';
import { mayGoOn } from './unconfirmed';

type DeviceId = Device['id'];

const path = '/devices/{deviceId}/mock-location';
const pathOf = (deviceId: DeviceId) => ({ params: { path: { deviceId } } });

const locationOptions = (api: Api, deviceId: DeviceId) =>
  queryOptions({
    queryKey: mockLocationKeys.one(deviceId),
    queryFn: ({ signal }) => unwrap(api.GET(path, { ...pathOf(deviceId), signal })),
  });

export function useMockLocation(deviceId: DeviceId) {
  const { api } = useHub();
  return useQuery(locationOptions(api, deviceId));
}

function useNotes() {
  const { api } = useHub();
  const now = useNow();
  const query = useQuery({
    queryKey: mockLocationKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/mock-locations', { signal })),
  });
  const notes = query.data?.items.filter((note) => note.state === 'running' || mayGoOn(note, now));
  return { query, notes };
}

export function useMockLocationNote(deviceId: DeviceId): MockLocationNote | undefined {
  const { query, notes } = useNotes();
  useTellMissing(query, t`mock location`);
  return notes?.find((note) => note.deviceId === deviceId);
}

export function useHasMockLocation(): (deviceId: DeviceId) => boolean {
  const { notes } = useNotes();
  return (deviceId) => notes?.some((note) => note.deviceId === deviceId) ?? false;
}

function useKeep(deviceId: DeviceId) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return (location: Answer<MockLocation>) => {
    const { queryKey } = locationOptions(api, deviceId);
    const before = queryClient.getQueryData(queryKey);
    if (!before || before.revision <= location.revision) {
      queryClient.setQueryData(queryKey, location);
    }
    return queryClient.invalidateQueries({ queryKey: mockLocationKeys.list });
  };
}

export type Wanted = Pick<Movement, 'metersPerSecond' | 'repeat'> & {
  readonly points: Movement['points'];
  readonly minutes: number;
  readonly drawn?: Draft['points'];
};

export function useStart(deviceId: DeviceId) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const keep = useKeep(deviceId);
  return useMutation({
    mutationFn: ({ points, metersPerSecond, repeat, minutes }: Wanted) => {
      const body = { points: [...points], metersPerSecond, repeat, minutes };
      return unwrap(api.PUT(path, { ...pathOf(deviceId), body }));
    },
    onSuccess: (location, { drawn }) => {
      if (drawn) drawOn(deviceId).hasSent(drawn);
      return keep(location);
    },
    onError: (error) => {
      showFailure(t`Could not start`, error, t`It is unknown whether it started`);
      return queryClient.invalidateQueries({ queryKey: mockLocationKeys.one(deviceId) });
    },
  });
}

export type Change = Partial<Pick<Movement, 'metersPerSecond' | 'isPaused'>> & {
  readonly minutes?: number;
};

export function useChange(deviceId: DeviceId) {
  const { api } = useHub();
  return useMutation({
    mutationFn: (body: Change) => unwrap(api.PATCH(path, { ...pathOf(deviceId), body })),
    onSuccess: useKeep(deviceId),
    onError: (error) => showFailure(t`Could not change it`, error),
  });
}

export function useStop(deviceId: DeviceId) {
  const { api } = useHub();
  return useMutation({
    mutationFn: () => unwrap(api.DELETE(path, pathOf(deviceId))),
    onSuccess: useKeep(deviceId),
    onError: (error) => showFailure(t`Could not stop`, error, t`It is unknown whether it stopped`),
  });
}

export type Road = {
  readonly points: Movement['points'] | undefined;
  readonly credit: readonly { readonly text: string; readonly url: string }[];
  readonly isSearching: boolean;
  readonly problem: string | undefined;
};

type Wishes = Pick<Draft, 'points' | 'going' | 'followsRoads' | 'repeat'>;

export function useRoad({ points, going, followsRoads, repeat }: Wishes): Road {
  const { api } = useHub();
  const stops = repeat === 'loop' ? [...points, ...points.slice(0, 1)] : points;
  const isWanted = followsRoads && points.length > 1;
  const { data, error, isFetching, isPlaceholderData } = useQuery({
    queryKey: mapKeys.road(going, stops),
    queryFn: ({ signal }) =>
      unwrap(api.POST('/map/route', { body: { points: [...stops], by: going }, signal })),
    enabled: isWanted,
    placeholderData: keepPreviousData,
    staleTime: Infinity,
    retry: false,
  });
  if (!isWanted) return { points: undefined, credit: [], isSearching: false, problem: undefined };
  return {
    points: error ? undefined : data?.points,
    credit: data?.credit ?? [],
    isSearching: isFetching || isPlaceholderData,
    problem: problemOf(error),
  };
}

export function useFindPlaces() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (words: string): Promise<{ readonly items: readonly MapPlace[] }> =>
      queryClient.query({
        queryKey: mapKeys.places(words),
        queryFn: ({ signal }) =>
          unwrap(api.GET('/map/places', { params: { query: { words } }, signal })),
        staleTime: Infinity,
      }),
  });
}
