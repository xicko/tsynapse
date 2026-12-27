import { t } from '@lingui/core/macro';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { BottomSheet } from '../components/bottom-sheet';
import { useShowsDialogs } from '../components/dialog-window';
import { FieldNote } from '../components/field-note';
import { SheetButton, SheetButtons } from '../components/sheet-buttons';
import { SheetManager, type SheetDefinition, type SheetProps } from '../sheets';
import type { Opened, Picked } from './parts/pick';
import { TypedValue, useTypedValue } from './parts/typed-value';

const sheetId = 'picker-sheet';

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
  const typed = useTypedValue({ writing, value, canBeEmpty, problemOf, onChange: setValue });
  const problem = value && problemOf?.(value);
  const isEmptied = value === '' && canBeEmpty && Boolean(request.value);
  const isReady = (Boolean(value) || isEmptied) && !problem;
  const finish = () => {
    if (isReady) close({ value });
  };
  return (
    <>
      {isTypedHere ? (
        <YStack>
          <XStack>
            <TypedValue
              label={t`Write ${{ title: title.toLowerCase() }}`}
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
        onFinish={(next) => close({ value: next })}
      />
      <FieldNote hint={noteOf?.(value)} error={problem} />
      <SheetButtons>
        {canBeEmpty && request.value ? (
          <SheetButton
            icon="clear"
            onPress={() => close({ value: undefined })}
          >{t`Clear`}</SheetButton>
        ) : (
          <SheetButton icon="dismiss" onPress={() => close()}>{t`Cancel`}</SheetButton>
        )}
        <SheetButton look="primary" icon="agree" disabled={!isReady} onPress={finish}>
          {t({ message: 'Done', context: 'a button that closes a list' })}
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
