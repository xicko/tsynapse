import { Button } from '@tsynapse/ui';
import { ArrowLeft } from '@tamagui/lucide-icons';
import { router, type Href } from 'expo-router';

export function BackOrTo({ fallback }: { readonly fallback: Href }) {
  return (
    <Button
      look="ghost"
      aria-label="Back"
      width={44}
      height={44}
      p={0}
      icon={<ArrowLeft size={22} />}
      onPress={() => {
        if (router.canGoBack()) router.back();
        else router.replace(fallback);
      }}
    />
  );
}

export function BackButton() {
  return <BackOrTo fallback="/devices" />;
}
