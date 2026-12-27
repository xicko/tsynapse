import { ArrowLeft } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { PageTitle } from '@/navigation/details/page-title';
import { useHasDetails } from '@/navigation/layout-store';

type PullsHeadProps = {
  readonly title: string;
  readonly back: string;
  readonly onBack: () => void;
};

export function PullsHead({ title, back, onBack }: PullsHeadProps) {
  const isBeside = useHasDetails();
  if (!isBeside) return <PageTitle>{title}</PageTitle>;
  return (
    <XStack items="center">
      <IconButton label={back} icon={ArrowLeft} mt="$2" onPress={onBack} />
      <View flex={1}>
        <PageTitle>{title}</PageTitle>
      </View>
    </XStack>
  );
}
