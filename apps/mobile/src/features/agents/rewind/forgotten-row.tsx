import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { View } from 'tamagui';

type ForgottenRowProps = { readonly isOpen: boolean; readonly onToggle: () => void };

export function ForgottenRow({ isOpen, onToggle }: ForgottenRowProps) {
  const title = t`Rewound. The agent forgot this part.`;
  return (
    <View borderWidth="$line.hairline" borderColor="$borderColor" rounded="$4">
      <FoldHead open={isOpen} name={title} onToggle={onToggle}>
        <Text fontSize="$2" color="$textMuted">
          {title}
        </Text>
      </FoldHead>
    </View>
  );
}
