import { Text } from '@tsynapse/ui';

export function QuietLine({ children }: { readonly children: string }) {
  return (
    <Text px="$1" fontSize="$3" color="$textMuted">
      {children}
    </Text>
  );
}
