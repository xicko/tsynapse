import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { BottomSheet } from '../components/bottom-sheet';
import { useShowsDialogs, useSheetScrollLimit } from '../components/dialog-window';
import { FieldNote } from '../components/field-note';
import { SheetButton, SheetButtons } from '../components/sheet-buttons';
import { ScrollView, SheetManager, type SheetDefinition, type SheetProps } from '../sheets';
import type { Opened, Picked } from './parts/pick';
import { TypedValue, useTypedValue } from './parts/typed-value';

const sheetId = 'picker-sheet';
const shareOfWindow = 0.7;

declare module '../sheets' {
  interface Sheets {
    'picker-sheet': SheetDefinition<{ payload: Opened; returnValue: Picked | undefined }>;
  }
}

const close = (picked?: Picked) => void SheetManager.hide(sheetId, { payload: picked });

function PickerBody({ request, Choosing }: Opened) {
  const { title, writing, isTyped, canBeEmpty, problemOf, noteOf, closesAtOnce } = request;
  const [value, setValue] = useState(request.value);
  const isTypedHere = !useShowsDialogs() && isTyped;
  const maxHeight = useSheetScrollLimit(shareOfWindow);
  const typed = useTypedValue({ writing, value, canBeEmpty, problemOf, onChange: setValue });
  const problem = value && problemOf?.(value);
  const isReady = Boolean(value) && !problem;
  const finish = () => {
    if (isReady) close({ value });
  };
  return (
    <>
      <ScrollView style={{ maxHeight }} keyboardShouldPersistTaps="handled">
        <YStack gap="$4">
          {isTypedHere ? (
            <YStack>
              <XStack>
                <TypedValue
                  label={`Write ${title.toLowerCase()}`}
                  text={typed.text}
                  example={writing.example}
                  isWrong={typed.problem !== undefined}
                  onType={typed.type}
                  onLeave={typed.leave}
                  onSubmit={finish}
                />
              </XStack>
              <FieldNote error={typed.problem} />
            </YStack>
          ) : null}
          <Choosing
            label={title}
            value={value}
            request={request}
            onChange={(next) => {
              setValue(next);
              if (closesAtOnce && next) close({ value: next });
            }}
          />
          <FieldNote hint={value && noteOf?.(value)} error={problem} />
        </YStack>
      </ScrollView>
      <SheetButtons>
        {canBeEmpty && request.value ? (
          <SheetButton onPress={() => close({ value: undefined })}>Clear</SheetButton>
        ) : (
          <SheetButton onPress={() => close()}>Cancel</SheetButton>
        )}
        <SheetButton look="primary" disabled={!isReady} onPress={finish}>
          Done
        </SheetButton>
      </SheetButtons>
    </>
  );
}

export function PickerSheet({ payload }: SheetProps<'picker-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={payload?.request.title ?? ''}>
      {payload ? <PickerBody {...payload} /> : null}
    </BottomSheet>
  );
}
