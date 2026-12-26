import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

export function ClipboardProblem({ problem }: { readonly problem: string | null }) {
  return (
    <Reveal open={problem !== null}>
      <Text fontSize="$2" color="$dangerText" aria-live="polite">
        {problem}
      </Text>
    </Reveal>
  );
}
