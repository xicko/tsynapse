import { t } from '@lingui/core/macro';
import { useDirection } from '@tamagui/use-direction';
import { View, XStack } from 'tamagui';

import { Dots } from './dots/dots';
import { inside } from './shown-pages';
import { Text } from '../components/text';

type PageDotsProps = {
  readonly label: string;
  readonly page: number;
  readonly pages: number;
  readonly onChange: (page: number) => void;
};

const mostDots = 7;

function Dot({ isHere }: { readonly isHere: boolean }) {
  return (
    <View width="$5" items="center">
      <View
        width="$2"
        height="$2"
        rounded="$round"
        animation="quick"
        animateOnly={['transform', 'backgroundColor']}
        scale={isHere ? 1.25 : 0.75}
        bg={isHere ? '$accent' : '$borderStrong'}
      />
    </View>
  );
}

export function PageDots({ label, page: wanted, pages, onChange }: PageDotsProps) {
  const isMirrored = useDirection() === 'rtl';
  if (pages <= 1) return null;
  const page = inside(wanted, pages);
  const hasDots = pages <= mostDots;
  const said = t`Page ${{ page: page.toLocaleString('en') }} of ${{ pages: pages.toLocaleString('en') }}`;
  return (
    <Dots
      label={label}
      said={said}
      index={page - 1}
      count={pages}
      hasDots={hasDots}
      isMirrored={isMirrored}
      onChoose={(index) => {
        if (index !== page - 1) onChange(index + 1);
      }}
    >
      <XStack height="$8" minW="$11" items="center" justify="center">
        {hasDots ? (
          Array.from({ length: pages }, (_, index) => (
            <Dot key={index} isHere={index === page - 1} />
          ))
        ) : (
          <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
            {said}
          </Text>
        )}
      </XStack>
    </Dots>
  );
}
