import { Text, View } from 'tamagui';

export type Notice = { readonly text: string; readonly count?: number };

const mostShown = 9;
const largestBadgeScale = 1.4;

function Badge({ count }: { readonly count: number }) {
  return (
    <View
      position="absolute"
      t="$-1.5"
      l="$3.5"
      minW={18}
      minH={18}
      px="$1"
      rounded="$round"
      items="center"
      justify="center"
      bg="$accent"
    >
      <Text fontSize={11} maxFontSizeMultiplier={largestBadgeScale} fontWeight="700" color="$white">
        {count > mostShown ? `${mostShown}+` : count}
      </Text>
    </View>
  );
}

function Dot() {
  return (
    <View
      testID="problem-dot"
      position="absolute"
      t="$-0.5"
      r="$-1"
      width={9}
      height={9}
      rounded="$round"
      bg="$dangerText"
    />
  );
}

export function NoticeMark({ notice }: { readonly notice: Notice | undefined }) {
  if (!notice) return null;
  return notice.count === undefined ? <Dot /> : <Badge count={notice.count} />;
}
