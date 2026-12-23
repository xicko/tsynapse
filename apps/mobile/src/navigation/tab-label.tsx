import { View, type LayoutChangeEvent } from 'react-native';
import { Text } from 'tamagui';

const fontSize = 10;
const largestScale = 2;
const usualLetterWidth = 0.47;
const spaceAround = 4;

export function estimateLabelWidth(title: string, fontScale: number): number {
  const letters = title.length * usualLetterWidth * fontSize;
  return Math.ceil(letters * Math.min(fontScale, largestScale)) + spaceAround;
}

type TabLabelProps = { readonly title: string; readonly active?: boolean };

export function TabLabel({ title, active = false }: TabLabelProps) {
  return (
    <Text
      fontSize={fontSize}
      maxFontSizeMultiplier={largestScale}
      numberOfLines={1}
      text="center"
      fontWeight="600"
      color={active ? '$accentText' : '$textMuted'}
    >
      {title}
    </Text>
  );
}

type LabelRulerProps = {
  readonly titles: readonly string[];
  readonly onMeasure: (title: string, width: number) => void;
};

export function LabelRuler({ titles, onMeasure }: LabelRulerProps) {
  return (
    <View
      aria-hidden
      testID="label-ruler"
      style={{ position: 'absolute', height: 0, overflow: 'hidden', opacity: 0 }}
    >
      {titles.map((title) => (
        <View
          key={title}
          testID={`ruler ${title}`}
          style={{ alignSelf: 'flex-start' }}
          onLayout={({ nativeEvent }: LayoutChangeEvent) =>
            onMeasure(title, Math.ceil(nativeEvent.layout.width) + spaceAround)
          }
        >
          <TabLabel title={title} />
        </View>
      ))}
    </View>
  );
}
