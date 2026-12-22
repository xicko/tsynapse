import { Text } from 'tamagui';

export function Problem({ message }: { readonly message: string | undefined }) {
  if (message === undefined) return null;
  return (
    <Text role="alert" fontSize="$2" color="$red9">
      {message}
    </Text>
  );
}
