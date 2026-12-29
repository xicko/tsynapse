import { t } from '@lingui/core/macro';
import type { Device, UpdatePlaceInputBody } from '@tsynapse/api';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { BottomSheet, ChoiceGroup, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useItemsOf } from '@/queries/items-of';

import { besideOf, homeChoiceOf, placeName, type HomeChoice } from './device-place';
import { useDevice, useDevices } from './devices-queries';
import { deviceKeys } from './keys';

const sheetId = 'place-sheet';
const longestName = 64;

const choices = [
  { value: 'automatic', label: t`Automatic` },
  { value: 'yes', label: t`Yes` },
  { value: 'no', label: t`No` },
] as const;

const hints: Record<HomeChoice, string | undefined> = {
  automatic: t`Home is where a phone is with the hub, or with most of your computers.`,
  yes: undefined,
  no: t`tsynapse never takes this place for your home.`,
};

declare module '@tsynapse/ui/sheets' {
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
    failed: t`The place was not saved`,
  });
  const save = () =>
    void form.save(async () => {
      await mutateAsync({ name: name.trim(), home });
      return { title: t`Place saved` };
    });
  return (
    <>
      <TextField
        label={t`Name`}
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
        label={t`Is this your home?`}
        choices={choices}
        selected={home}
        hint={hints[home]}
        error={form.problems.home}
        onSelect={setHome}
      />
      <FormButtons
        submitLabel={t`Save`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

function PlaceOf({ deviceId }: { readonly deviceId: string }) {
  const query = useDevice(deviceId);
  const { data: device } = query;
  useTellMissing(query, t`device`);
  const devices = useItemsOf(useDevices(), t`devices`);
  const there = device && [device.displayName, ...besideOf(device, devices)].join(', ');
  return (
    <BottomSheet id={sheetId} title={t`Place`} subtitle={there}>
      {device?.place ? <PlaceForm key={device.place.id} place={device.place} /> : null}
    </BottomSheet>
  );
}

export function PlaceSheet({ payload }: SheetProps<'place-sheet'>) {
  return payload ? <PlaceOf deviceId={payload.deviceId} /> : null;
}
