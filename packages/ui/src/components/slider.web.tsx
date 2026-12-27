import { useEffect, useRef, useState, type CSSProperties } from 'react';
import type { LayoutChangeEvent } from 'react-native';
import { useSharedValue } from 'react-native-reanimated';
import { View } from 'tamagui';

import { FieldFrame, useFieldWords } from './field-frame';
import { SliderThumb, SliderTrack, type SliderProps } from './slider-look';
import { shareOf } from './slider-scale';
import { useSettledShare } from './use-settled-share';

const over: CSSProperties = {
  position: 'absolute',
  inset: 0,
  width: '100%',
  height: '100%',
  margin: 0,
  opacity: 0,
  cursor: 'pointer',
  touchAction: 'pan-y',
};

export function Slider({
  label,
  hint,
  error,
  labelShown = true,
  value,
  shown,
  least = 0,
  most = 100,
  step,
  disabled = false,
  onSlide,
  onChoose,
}: SliderProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  const field = useRef<HTMLInputElement>(null);
  const [held, setHeld] = useState<number>();
  const [isMarked, setMarked] = useState(false);
  const now = held ?? value;
  const width = useSharedValue(0);
  const share = useSettledShare(shareOf(now, { least, most, step }), false);

  const hold = (wanted: number | undefined) => {
    setHeld(wanted);
    onSlide?.(wanted);
  };

  useEffect(() => {
    const input = field.current;
    const choose = () => {
      const wanted = Number(input?.value);
      setHeld(undefined);
      onSlide?.(undefined);
      if (wanted !== value) onChoose(wanted);
    };
    input?.addEventListener('change', choose);
    return () => input?.removeEventListener('change', choose);
  }, [value, onSlide, onChoose]);

  return (
    <FieldFrame
      {...words}
      noteId={noteId}
      shown={shown}
      labelShown={labelShown}
      disabled={disabled}
    >
      <View
        height="$true"
        justify="center"
        rounded="$round"
        onLayout={({ nativeEvent }: LayoutChangeEvent) => width.set(nativeEvent.layout.width)}
        {...(isMarked
          ? { outlineColor: '$outlineColor', outlineStyle: 'solid', outlineWidth: 2 }
          : {})}
      >
        <SliderTrack to={share} width={width} />
        <SliderThumb at={share} width={width} />
        <input
          {...said}
          ref={field}
          type="range"
          aria-valuetext={shown}
          disabled={disabled}
          min={least}
          max={most}
          step={step}
          value={now}
          style={disabled ? { ...over, cursor: 'default' } : over}
          onInput={({ currentTarget }) => hold(Number(currentTarget.value))}
          onChange={() => undefined}
          onFocus={({ currentTarget }) => setMarked(currentTarget.matches(':focus-visible'))}
          onBlur={() => setMarked(false)}
        />
      </View>
    </FieldFrame>
  );
}
