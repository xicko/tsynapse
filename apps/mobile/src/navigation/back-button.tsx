import { ArrowLeft } from '@tamagui/lucide-icons';
import { router } from 'expo-router';
import { Button } from 'tamagui';

export function BackButton() {
  return (
    <Button
      chromeless
      aria-label="Back"
      width={44}
      height={44}
      p={0}
      icon={<ArrowLeft size={22} />}
      onPress={() => {
        if (router.canGoBack()) router.back();
        else router.replace('/devices');
      }}
    />
  );
}
