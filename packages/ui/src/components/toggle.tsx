import { View } from 'tamagui';

const width = 48;
const height = 28;
const inset = 3;
const thumb = height - inset * 2;

export function ToggleTrack({ on }: { readonly on: boolean }) {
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
      />
    </View>
  );
}
