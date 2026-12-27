import { Copy, EllipsisVertical, Pencil, Trash2 } from '@tamagui/lucide-icons';
import {
  Button,
  confirm,
  type MenuItem,
  menuTrigger,
  showMenu,
  showToast,
  Text,
} from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { nothingHappens, State, type ShownProps, type SpecimenGroup } from '../specimen';

import { openGallerySheet } from '../gallery-sheet';

const icons = [Pencil, Copy, Trash2];

function itemsFrom(labels: readonly string[]): readonly MenuItem[] {
  return labels.map((label, index) => ({
    name: String(index),
    label,
    icon: icons[index % icons.length] ?? Pencil,
    danger: index === labels.length - 1 && index > 0,
    blocked: index === 1 ? 'Not possible now' : undefined,
    part: index > 1 ? 'More' : undefined,
    ...(index === 0 ? { chosen: true, detail: 'Chosen now' } : {}),
    run: nothingHappens,
  }));
}

function Menus({ data }: ShownProps) {
  const items = itemsFrom(data.labels);
  return (
    <YStack gap="$3">
      <Button icon={EllipsisVertical} onPress={(pressed) => showMenu(data.line, items, pressed)}>
        Open a menu
      </Button>
      <Text
        p="$3"
        borderWidth="$line.hairline"
        borderColor="$borderColor"
        {...menuTrigger(data.line, items)}
      >
        Right click here, or hold
      </Text>
    </YStack>
  );
}

function Questions({ data }: ShownProps) {
  const [label = ''] = data.labels;
  const ask = (destroys: boolean) =>
    void confirm({
      title: data.line,
      message: data.text,
      confirmLabel: label,
      icon: destroys ? 'delete' : 'agree',
      destroys,
    });
  return (
    <XStack gap="$2" flexWrap="wrap">
      <Button onPress={() => ask(false)}>Ask</Button>
      <Button look="danger" onPress={() => ask(true)}>
        Ask before deleting
      </Button>
    </XStack>
  );
}

function Toasts({ data }: ShownProps) {
  const [label = ''] = data.labels;
  return (
    <XStack gap="$2" flexWrap="wrap">
      <Button onPress={() => showToast({ title: data.line })}>Only a title</Button>
      <Button onPress={() => showToast({ title: data.line, message: data.text })}>
        With a message
      </Button>
      <Button onPress={() => showToast({ title: data.line, message: data.text, tone: 'info' })}>
        Something began
      </Button>
      <Button
        onPress={() => showToast({ title: data.line, message: data.problem, tone: 'warning' })}
      >
        Not sure
      </Button>
      <Button onPress={() => showToast({ title: data.line, message: data.problem, tone: 'error' })}>
        A problem
      </Button>
      <Button
        onPress={() => showToast({ title: data.line, action: { label, onPress: nothingHappens } })}
      >
        With a button
      </Button>
    </XStack>
  );
}

function Sheets({ data }: ShownProps) {
  return (
    <State name="opens in the theme of the app">
      <Button self="flex-start" onPress={() => openGallerySheet(data)}>
        Open a sheet
      </Button>
    </State>
  );
}

export const windows: SpecimenGroup = {
  title: 'Sheets, menus and messages',
  specimens: [
    { name: 'BottomSheet', Shown: Sheets },
    { name: 'confirm', also: ['ConfirmSheet'], Shown: Questions },
    { name: 'showMenu', also: ['menuTrigger', 'MenuHost', 'MenuSheet'], Shown: Menus },
    { name: 'showToast', also: ['ToastHost'], Shown: Toasts },
  ],
};
