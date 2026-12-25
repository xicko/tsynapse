import type { Device, UpdatePlaceInputBody } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { BottomSheet, ChoiceGroup, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { besideOf, homeChoiceOf, placeName, type HomeChoice } from './device-place';
import { useDevice, useDevices } from './devices-queries';
import { deviceKeys } from './keys';

const sheetId = 'place-sheet';
const longestName = 64;

const choices = [
  { value: 'automatic', label: 'Automatic' },
  { value: 'yes', label: 'Yes' },
  { value: 'no', label: 'No' },
] as const;

const hints: Record<HomeChoice, string> = {
  automatic: 'tsynapse finds it by itself: home is where the hub and a phone are together.',
  yes: 'You can have more than one home, for example with a guest Wi-Fi.',
  no: 'tsynapse never takes this place for your home.',
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'place-sheet': SheetDefinition<{ payload: { readonly deviceId: string } }>;
  }
}

function useChangePlace(placeId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdatePlaceInputBody) =>
      unwrap(api.PATCH('/places/{placeId}', { params: { path: { placeId } }, body })),
    onSettled: () =>
      Promise.all(
        [deviceKeys.list, deviceKeys.details].map((queryKey) =>
          queryClient.invalidateQueries({ queryKey }),
        ),
      ),
  });
}

type PlaceFormProps = { readonly place: NonNullable<Device['place']> };

function PlaceForm({ place }: PlaceFormProps) {
  const [name, setName] = useState(place.name ?? '');
  const [home, setHome] = useState(homeChoiceOf(place));
  const { mutateAsync } = useChangePlace(place.id);
  const form = useSheetForm({
    sheetId,
    fields: ['name', 'home'],
    failed: 'The place was not saved',
  });
  const save = () =>
    void form.save(async () => {
      await mutateAsync({ name: name.trim(), home });
      return { title: 'Place saved' };
    });
  return (
    <>
      <TextField
        label="Name"
        placeholder={placeName({ ...place, name: undefined })}
        value={name}
        error={form.problems.name}
        maxLength={longestName}
        autoCapitalize="sentences"
        autoComplete="off"
        returnKeyType="done"
        onChangeText={(text) => {
          setName(text);
          form.forget('name');
        }}
        onSubmitEditing={save}
      />
      <ChoiceGroup
        label="Is this your home?"
        choices={choices}
        selected={home}
        hint={hints[home]}
        error={form.problems.home}
        onSelect={setHome}
      />
      <FormButtons
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

function PlaceOf({ deviceId }: { readonly deviceId: string }) {
  const { data: device } = useDevice(deviceId);
  const { data: devices = [] } = useDevices();
  const there = device && [device.displayName, ...besideOf(device, devices)].join(', ');
  return (
    <BottomSheet id={sheetId} title="Place" subtitle={there}>
      {device?.place ? <PlaceForm key={device.place.id} place={device.place} /> : null}
    </BottomSheet>
  );
}

export function PlaceSheet({ payload }: SheetProps<'place-sheet'>) {
  return payload ? <PlaceOf deviceId={payload.deviceId} /> : null;
}
