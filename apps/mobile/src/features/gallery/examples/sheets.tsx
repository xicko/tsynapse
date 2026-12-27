import {
  Copy,
  EllipsisVertical,
  Info,
  Pencil,
  SlidersHorizontal,
  Trash2,
} from '@tamagui/lucide-icons';
import {
  Button,
  confirm,
  IconButton,
  type MenuItem,
  menuTrigger,
  showMenu,
  Text,
} from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { Popover } from '@tsynapse/ui/popover/popover';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import type { Examples } from '../catalog';
import { InLine, nothingHappens, type ShownProps, State } from '../example';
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
  const ask = (because: 'access' | 'lost') =>
    void confirm({
      title: data.line,
      message: data.text,
      confirmLabel: label,
      icon: because === 'lost' ? 'delete' : 'agree',
      because,
    });
  return (
    <XStack gap="$2" flexWrap="wrap">
      <Button onPress={() => ask('access')}>Ask</Button>
      <Button look="danger" onPress={() => ask('lost')}>
        Ask before deleting
      </Button>
    </XStack>
  );
}

function Sheets({ data }: ShownProps) {
  return (
    <State name="opens in the theme of the app">
      <InLine>
        <Button onPress={() => openGallerySheet(data)}>Open a sheet</Button>
        <Button onPress={() => openGallerySheet(data, true)}>Open a long form</Button>
      </InLine>
    </State>
  );
}

function Popovers({ data }: ShownProps) {
  const [on, setOn] = useState(true);
  const [label = ''] = data.labels;
  return (
    <InLine>
      <Popover
        title={data.line}
        opener={(opens) => <IconButton {...opens} label="What this means" icon={Info} />}
      >
        <Text color="$textMuted">{data.text}</Text>
      </Popover>
      <Popover
        title="What to show"
        opener={(opens) => (
          <Button {...opens} look="outline" icon={SlidersHorizontal}>
            {label || 'Show'}
          </Button>
        )}
      >
        {(close) => (
          <>
            <Checkbox label={data.line} value={on} onChange={setOn} />
            <Button look="outline" onPress={close}>
              Done
            </Button>
          </>
        )}
      </Popover>
    </InLine>
  );
}

export const examples: Examples<'sheets'> = {
  BottomSheet: {
    Shown: Sheets,
    states: {
      disabled: 'the button that opens it is off instead',
      busy: 'what it holds says so',
      error: 'what it holds says so',
      empty: 'without content it is not opened',
    },
  },
  confirm: {
    Shown: Questions,
    states: {
      disabled: 'a question can always be answered',
      busy: 'it closes with the answer, and the button that asked waits',
      error: 'what failed is said where it was asked',
      empty: 'a question always has words',
    },
  },
  showMenu: {
    Shown: Menus,
    states: {
      disabled: 'a line that is off says why, as the second one here',
      busy: 'it closes with the choice, and the page says what happens now',
      error: 'it closes with the choice, and a message says what failed',
      empty: 'without a line there is no button for it',
    },
  },
  Popover: {
    Shown: Popovers,
    states: {
      disabled: 'the button that opens it is off instead',
      busy: 'what it holds says so',
      error: 'what it holds says so',
      empty: 'without anything to say there is no button for it',
    },
  },
};
