import { View } from 'tamagui';

export const thumbSize = 24;
const trackHeight = 6;

export type SliderProps = {
  readonly label: string;
  readonly value: number;
  readonly shown: string;
  readonly least?: number;
  readonly most?: number;
  readonly step: number;
  readonly testID?: string;
  readonly onSlide?: (value: number | undefined) => void;
  readonly onChoose: (value: number) => void;
};

export function SliderLook({ share }: { readonly share: number }) {
  return (
    <>
      <View
        height={trackHeight}
        mx={thumbSize / 2}
        rounded="$round"
        bg="$borderStrong"
        overflow="hidden"
        pointerEvents="none"
      >
        <View height={trackHeight} width={`${share * 100}%`} bg="$accent" />
      </View>
      <View position="absolute" l={0} r={thumbSize} pointerEvents="none">
        <View
          l={`${share * 100}%`}
          width={thumbSize}
          height={thumbSize}
          rounded="$round"
          bg="$accent"
          borderWidth={3}
          borderColor="$surface"
        />
      </View>
    </>
  );
}
