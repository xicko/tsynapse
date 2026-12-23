import { Spinner, View } from 'tamagui';

import { FadeIn } from './fade-in';

const width = 48;
const height = 28;
const inset = 3;
const thumb = height - inset * 2;

const shortWait = 150;

type ToggleTrackProps = { readonly on: boolean; readonly busy?: boolean };

export function ToggleTrack({ on, busy = false }: ToggleTrackProps) {
  return (
    <View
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
        animateOnly={['transform']}
        width={thumb}
        height={thumb}
        rounded="$round"
        bg="$white"
        x={on ? width - height : 0}
        items="center"
        justify="center"
      >
        {busy ? (
          <FadeIn after={shortWait}>
            <Spinner size="small" color="$accent" scale={0.7} />
          </FadeIn>
        ) : null}
      </View>
    </View>
  );
}
