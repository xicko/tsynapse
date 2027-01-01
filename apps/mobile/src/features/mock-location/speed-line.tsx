import { t } from '@lingui/core/macro';
import { Pencil } from '@tamagui/lucide-icons';
import { QuietButton, Slider, SmoothHeight, Swap } from '@tsynapse/ui';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import { useState } from 'react';
import { View, XStack } from 'tamagui';

import { kmhAt, lastStep, leastKmh, mostKmh, stepOf } from './speeds';

type SpeedLineProps = {
  readonly kmh: number;
  readonly disabled?: boolean;
  readonly tellsWhileTyped?: boolean;
  readonly onChange: (kmh: number) => void;
};

type TypedSpeedProps = Pick<SpeedLineProps, 'kmh' | 'tellsWhileTyped' | 'onChange'> & {
  readonly onDone: () => void;
};

function TypedSpeed({ kmh, tellsWhileTyped = false, onChange, onDone }: TypedSpeedProps) {
  const [first] = useState(kmh);
  const [typed, setTyped] = useState<number | undefined>(kmh);
  return (
    <NumberField
      autoFocus
      isPlain
      label={t`Speed`}
      unit={t`km/h`}
      value={typed}
      least={leastKmh}
      most={mostKmh}
      onChange={(next) => {
        setTyped(next);
        if (tellsWhileTyped && next !== undefined) onChange(next);
      }}
      onDone={() => {
        if (typed !== undefined && typed !== first) onChange(typed);
        onDone();
      }}
    />
  );
}

export function SpeedLine({
  kmh,
  disabled = false,
  tellsWhileTyped = false,
  onChange,
}: SpeedLineProps) {
  const [held, setHeld] = useState<number>();
  const [isTyping, setTyping] = useState(false);
  const shown = held === undefined ? kmh : kmhAt(held);
  const inWords = t`${shown} km/h`;
  return (
    <SmoothHeight>
      <Swap at={isTyping ? 'typed' : 'slid'}>
        {isTyping ? (
          <TypedSpeed
            kmh={kmh}
            tellsWhileTyped={tellsWhileTyped}
            onChange={onChange}
            onDone={() => setTyping(false)}
          />
        ) : (
          <XStack items="center" gap="$3">
            <View flex={1} minW={0}>
              <Slider
                label={t`Speed`}
                labelShown={false}
                value={stepOf(kmh)}
                shown={inWords}
                most={lastStep}
                step={1}
                disabled={disabled}
                onSlide={setHeld}
                onChoose={(step) => onChange(kmhAt(step))}
              />
            </View>
            <QuietButton
              icon={Pencil}
              tone="full"
              atEnd
              others={[t`${mostKmh} km/h`]}
              aria-label={t`Type the speed. Now ${inWords}`}
              disabled={disabled}
              onPress={() => setTyping(true)}
            >
              {inWords}
            </QuietButton>
          </XStack>
        )}
      </Swap>
    </SmoothHeight>
  );
}
