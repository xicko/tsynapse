import { Copy } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';
import { View } from 'tamagui';

import { copyText } from '@/components/copy-text';

const height = 44;

type AnswerFooterProps = { readonly copies: string | undefined; readonly live?: boolean };

export function AnswerFooter({ copies, live = false }: AnswerFooterProps) {
  if (copies === undefined) return null;
  return (
    <View height={height} mt="$-2" ml="$-2" items="flex-start">
      {live ? null : (
        <FadeIn>
          <Button
            look="ghost"
            height={height}
            px="$2"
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
