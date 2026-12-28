import { t } from '@lingui/core/macro';
import {
  Problem,
  Reveal,
  SheetButton,
  SheetButtons,
  useHeldTyping,
  type PictureName,
} from '@tsynapse/ui';
import { SheetFooter, useShowFirstWrong } from '@tsynapse/ui/sheets';
import { useEffect, useRef, useState } from 'react';
import { YStack } from 'tamagui';

type FormButtonsProps = {
  readonly submitLabel: string;
  readonly icon: PictureName;
  readonly busy: boolean;
  readonly disabled?: boolean;
  readonly problem?: string | undefined;
  readonly onCancel: () => void;
  readonly onSubmit: () => void;
};

function useAnsweredPress(busy: boolean, onSubmit: () => void) {
  const showFirstWrong = useShowFirstWrong();
  const [presses, setPresses] = useState(0);
  const answered = useRef(presses);
  useEffect(() => {
    if (busy || answered.current === presses) return undefined;
    answered.current = presses;
    return showFirstWrong?.();
  }, [busy, presses, showFirstWrong]);
  return () => {
    setPresses((before) => before + 1);
    onSubmit();
  };
}

export function FormButtons({
  submitLabel,
  icon,
  busy,
  disabled = false,
  problem,
  onCancel,
  onSubmit,
}: FormButtonsProps) {
  const press = useAnsweredPress(busy, onSubmit);
  useHeldTyping(busy);
  return (
    <SheetFooter>
      <YStack gap="$3">
        <Reveal open={problem !== undefined} inGap="$3">
          <Problem>{problem}</Problem>
        </Reveal>
        <SheetButtons>
          <SheetButton icon="dismiss" onPress={onCancel}>
            {t`Cancel`}
          </SheetButton>
          <SheetButton look="primary" icon={icon} busy={busy} disabled={disabled} onPress={press}>
            {submitLabel}
          </SheetButton>
        </SheetButtons>
      </YStack>
    </SheetFooter>
  );
}
