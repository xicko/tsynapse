import { useDirection } from '@tamagui/use-direction';
import { Spinner, View } from 'tamagui';

import { scale } from '../theme/scale';
import { oneOff } from '../theme/one-off';
import { FadeIn } from './fade-in';
import { shortWait } from './pressable';

const width = scale.size[8];
const height = oneOff(28, 'the track of a switch as on a phone');
const inset = oneOff(3, 'the knob keeps an even edge in its track');
const thumb = height - inset * 2;
const way = { ltr: width - height, rtl: height - width } as const;

type ToggleTrackProps = { readonly on: boolean; readonly busy?: boolean };

export function ToggleTrack({ on, busy = false }: ToggleTrackProps) {
  const direction = useDirection();
  return (
    <View
      aria-hidden
      animation="standard"
      animateOnly={['backgroundColor']}
      width={width}
      height={height}
      rounded="$round"
      p={inset}
      bg={on ? '$accent' : '$borderStrong'}
    >
      <View
        animation="standard"
        animateOnly={['transform', 'backgroundColor']}
        width={thumb}
        height={thumb}
        rounded="$round"
        bg={on ? '$onAccent' : '$white'}
        x={on ? way[direction] : 0}
        items="center"
        justify="center"
      >
        {busy ? (
          <FadeIn after={shortWait}>
            <Spinner aria-hidden size="small" color="$accent" scale={0.7} />
          </FadeIn>
        ) : null}
      </View>
    </View>
  );
}
