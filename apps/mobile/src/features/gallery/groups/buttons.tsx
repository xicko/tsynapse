import { Monitor, Pencil, Plus, Trash2 } from '@tamagui/lucide-icons';
import {
  Button,
  FloatingButton,
  FloatingButtons,
  HeaderButton,
  SheetButton,
  SheetButtons,
  type ButtonLook,
} from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';

import { nothingHappens, State, type ShownProps, type SpecimenGroup } from '../specimen';

const looks: readonly ButtonLook[] = [
  'primary',
  'secondary',
  'selected',
  'outline',
  'ghost',
  'danger',
];

function Buttons({ data }: ShownProps) {
  const [first = ''] = data.labels;
  return (
    <YStack gap="$4">
      {looks.map((look) => (
        <State key={look} name={look}>
          <XStack flexWrap="wrap" gap="$2">
            {data.labels.map((label, index) => (
              <Button key={index} look={look} onPress={nothingHappens}>
                {label}
              </Button>
            ))}
            <Button
              look={look}
              icon={Pencil}
              aria-label="Only a picture"
              onPress={nothingHappens}
            />
          </XStack>
        </State>
      ))}
      <State name="with a picture, pressed, disabled, busy">
        <XStack flexWrap="wrap" gap="$2">
          <Button icon={Monitor} onPress={nothingHappens}>
            {first}
          </Button>
          <Button forceStyle="press" onPress={nothingHappens}>
            {first}
          </Button>
          <Button disabled>{first}</Button>
          <Button busy>{first}</Button>
          <Button busy icon={Monitor}>
            {first}
          </Button>
        </XStack>
      </State>
    </YStack>
  );
}

function HeaderButtons() {
  return (
    <XStack>
      <HeaderButton label="Add" icon={Plus} onPress={nothingHappens} />
      <HeaderButton label="Add, disabled" icon={Plus} disabled onPress={nothingHappens} />
    </XStack>
  );
}

function Floating() {
  return (
    <View height={160}>
      <FloatingButtons>
        <FloatingButton label="Edit" icon={Pencil} onPress={nothingHappens} />
        <FloatingButton label="Add" icon={Plus} onPress={nothingHappens} />
      </FloatingButtons>
    </View>
  );
}

function ButtonsOfSheets({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      {data.labels.slice(0, 4).map((label, index) => (
        <SheetButtons key={index}>
          <SheetButton onPress={nothingHappens}>Cancel</SheetButton>
          <SheetButton look="primary" icon={Trash2} onPress={nothingHappens}>
            {label}
          </SheetButton>
        </SheetButtons>
      ))}
    </YStack>
  );
}

function ButtonsOfForms({ data }: ShownProps) {
  const [label = ''] = data.labels;
  const shared = {
    submitLabel: label,
    busyLabel: 'Saving…',
    icon: Plus,
    onCancel: nothingHappens,
    onSubmit: nothingHappens,
  };
  return (
    <YStack gap="$4">
      <State name="usual">
        <FormButtons {...shared} busy={false} />
      </State>
      <State name="busy">
        <FormButtons {...shared} busy />
      </State>
      <State name="disabled, with a problem">
        <FormButtons {...shared} busy={false} disabled problem={data.problem} />
      </State>
    </YStack>
  );
}

export const buttons: SpecimenGroup = {
  title: 'Buttons',
  specimens: [
    { name: 'Button', Shown: Buttons },
    { name: 'HeaderButton', Shown: HeaderButtons },
    { name: 'FloatingButtons', also: ['FloatingButton'], Shown: Floating },
    { name: 'SheetButtons', also: ['SheetButton'], Shown: ButtonsOfSheets },
    { name: 'FormButtons', Shown: ButtonsOfForms },
  ],
};
