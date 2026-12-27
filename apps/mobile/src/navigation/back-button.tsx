import { t } from '@lingui/core/macro';
import { IconButton } from '@tsynapse/ui';
import { ArrowLeft } from '@tamagui/lucide-icons';
import { router, type Href } from 'expo-router';

export function BackOrTo({ fallback }: { readonly fallback: Href }) {
  return (
    <IconButton
      label={t`Back`}
      icon={ArrowLeft}
      iconSize="$icon.large"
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
