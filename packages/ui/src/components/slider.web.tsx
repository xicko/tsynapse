import { useEffect, useRef, useState, type CSSProperties } from 'react';
import { View } from 'tamagui';

import { SliderLook, type SliderProps } from './slider-look';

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
  value,
  shown,
  least = 0,
  most = 100,
  step,
  onSlide,
  onChoose,
}: SliderProps) {
  const field = useRef<HTMLInputElement>(null);
  const [held, setHeld] = useState<number>();
  const [isMarked, setMarked] = useState(false);
  const now = held ?? value;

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
    <View
      height={44}
      justify="center"
      rounded="$round"
      {...(isMarked
        ? { outlineColor: '$outlineColor', outlineStyle: 'solid', outlineWidth: 2 }
        : {})}
    >
      <SliderLook share={(now - least) / (most - least)} />
      <input
        ref={field}
        type="range"
        aria-label={label}
        aria-valuetext={shown}
        min={least}
        max={most}
        step={step}
        value={now}
        style={over}
        onInput={({ currentTarget }) => hold(Number(currentTarget.value))}
        onChange={() => undefined}
        onFocus={({ currentTarget }) => setMarked(currentTarget.matches(':focus-visible'))}
        onBlur={() => setMarked(false)}
      />
    </View>
  );
}
