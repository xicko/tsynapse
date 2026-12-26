import type { ComponentType, ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import type { MockData } from './mock-data';

export type ShownProps = { readonly data: MockData };

export type Specimen = {
  readonly name: string;
  readonly also?: readonly string[];
  readonly of?: string;
  readonly Shown: ComponentType<ShownProps>;
};

export type SpecimenGroup = {
  readonly title: string;
  readonly specimens: readonly Specimen[];
};

type StateProps = { readonly name: string; readonly children: ReactNode };

export function State({ name, children }: StateProps) {
  return (
    <YStack gap="$1.5">
      <Text fontSize="$1" color="$textMuted">
        {name}
      </Text>
      {children}
    </YStack>
  );
}

export function InLine({ children }: { readonly children: ReactNode }) {
  return (
    <XStack items="center" flexWrap="wrap" gap="$3">
      {children}
    </XStack>
  );
}

export const nothingHappens = (): void => undefined;
