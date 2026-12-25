import { Copy } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';
import { View } from 'tamagui';

import { copyText } from '@/components/copy-text';

const height = 44;

type AnswerFooterProps = { readonly copies: string | undefined; readonly live?: boolean };

export function AnswerFooter({ copies, live = false }: AnswerFooterProps) {
  if (copies === undefined) return null;
  return (
    <View minH={height} items="flex-start">
      {live ? null : (
        <FadeIn>
          <Button
            look="outline"
            icon={Copy}
            color="$textMuted"
            onPress={() => void copyText(copies, 'Answer')}
          >
            Copy answer
          </Button>
        </FadeIn>
      )}
    </View>
  );
}
