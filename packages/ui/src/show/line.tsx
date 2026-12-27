import { Separator, styled, XStack } from 'tamagui';

import { Text } from '../components/text';

const colors = {
  quiet: { line: '$borderColor', text: '$textMuted' },
  strong: { line: '$borderStrong', text: '$textMuted' },
  info: { line: '$info', text: '$infoText' },
} as const;

type LineProps = {
  readonly label?: string;
  readonly tone?: keyof typeof colors;
  readonly vertical?: boolean;
};

export function Line({ label, tone = 'quiet', vertical = false }: LineProps) {
  const { line, text } = colors[tone];
  if (vertical) {
    return (
      <Separator
        vertical
        role="separator"
        aria-orientation="vertical"
        grow={0}
        self="stretch"
        x={0}
        borderColor={line}
      />
    );
  }
  if (!label) return <Separator role="separator" y={0} borderColor={line} />;
  return (
    <XStack role="separator" aria-label={label} items="center" gap="$3">
      <Separator y={0} borderColor={line} />
      <Text shrink={1} fontSize="$1" fontWeight="600" text="center" color={text}>
        {label}
      </Text>
      <Separator y={0} borderColor={line} />
    </XStack>
  );
}

export const LinedRow = styled(XStack, {
  items: 'center',
  gap: '$3',
  px: '$4',
  py: '$2.5',
  borderTopWidth: '$line.hairline',
  borderColor: '$borderColor',
});
