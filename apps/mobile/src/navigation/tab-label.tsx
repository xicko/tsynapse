import { View, type LayoutChangeEvent } from 'react-native';
import { Text } from 'tamagui';

import { tabs } from './tabs';

const fontSize = 11;
const largestScale = 2.5;
const usualLetterWidth = 0.46;
const longestTitle = Math.max(...tabs.map(({ title }) => title.length));

export function estimateLabelWidth(fontScale: number): number {
  return longestTitle * usualLetterWidth * fontSize * Math.min(fontScale, largestScale);
}

export function TabLabel({ title }: { readonly title: string }) {
  return (
    <Text
      fontSize={fontSize}
      maxFontSizeMultiplier={largestScale}
      numberOfLines={1}
      text="center"
      fontWeight="600"
      color="$accentText"
    >
      {title}
    </Text>
  );
}

type LabelRulerProps = { readonly onMeasure: (widestLabel: number) => void };

export function LabelRuler({ onMeasure }: LabelRulerProps) {
  const measure = ({ nativeEvent }: LayoutChangeEvent) =>
    onMeasure(Math.ceil(nativeEvent.layout.width) + 1);
  return (
    <View
      aria-hidden
      testID="label-ruler"
      style={{ position: 'absolute', height: 0, overflow: 'hidden', opacity: 0 }}
      onLayout={measure}
    >
      {tabs.map(({ name, title }) => (
        <TabLabel key={name} title={title} />
      ))}
    </View>
  );
}
