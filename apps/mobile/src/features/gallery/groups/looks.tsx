import { Bot } from '@tamagui/lucide-icons';
import { faded, scale, shadow, Text, TextPart } from '@tsynapse/ui';
import { View, YStack } from 'tamagui';

import { InLine, State, type ShownProps, type SpecimenGroup } from '../specimen';

const textSizes = ['$0.5', '$1', '$2', '$3', '$4', '$5', '$6', '$7'] as const;
const iconSizes = ['$icon.small', '$icon.standard', '$icon.large'] as const;
const fades = Object.entries(faded);
const shadows = Object.entries(shadow);

function measuresOf(size: (typeof textSizes)[number]): string {
  const step = size.slice(1) as keyof typeof scale.fontSize;
  return `${size}, ${scale.fontSize[step]} in ${scale.lineHeight[step]}`;
}

function Texts({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      {textSizes.map((size) => (
        <State key={size} name={measuresOf(size)}>
          <Text fontSize={size}>
            {data.line} <TextPart fontWeight="600">{data.labels[0]}</TextPart>
          </Text>
        </State>
      ))}
    </YStack>
  );
}

function Icons() {
  return (
    <InLine>
      {iconSizes.map((size) => (
        <State key={size} name={size}>
          <Bot size={size} color="$color" />
        </State>
      ))}
    </InLine>
  );
}

function Fades({ data }: ShownProps) {
  return (
    <InLine>
      {fades.map(([name, opacity]) => (
        <State key={name} name={`faded.${name}`}>
          <Text opacity={opacity}>{data.labels[0]}</Text>
        </State>
      ))}
    </InLine>
  );
}

function Shadows() {
  return (
    <InLine>
      {shadows.map(([name, boxShadow]) => (
        <State key={name} name={`shadow.${name}`}>
          <View width="$11" height="$9" m="$2" rounded="$4" bg="$raised" style={{ boxShadow }} />
        </State>
      ))}
    </InLine>
  );
}

export const looks: SpecimenGroup = {
  title: 'Sizes and looks',
  specimens: [
    { name: 'Text', also: ['TextPart'], Shown: Texts },
    { name: 'Icon sizes', of: 'the theme', Shown: Icons },
    { name: 'Fades', of: 'the theme', Shown: Fades },
    { name: 'Shadows', of: 'the theme', Shown: Shadows },
  ],
};
