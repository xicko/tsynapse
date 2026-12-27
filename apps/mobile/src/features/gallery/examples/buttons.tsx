import { Copy, Monitor, Pencil, Plus, Save, Trash2 } from '@tamagui/lucide-icons';
import {
  Button,
  type ButtonLook,
  FloatingButton,
  FloatingButtons,
  HeaderButton,
  IconButton,
  SheetButton,
  SheetButtons,
  showToast,
  Text,
} from '@tsynapse/ui';
import { ButtonGroup } from '@tsynapse/ui/content/button-group';
import { SplitButton } from '@tsynapse/ui/content/split-button';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import { Link } from '@tsynapse/ui/show/link';
import { View, XStack, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { WideButton } from '@/components/wide-button';
import { CardButton } from '@/features/agents/card-button';
import { CopyButton, CopyRow } from '@/features/devices/copy-button';
import { KeyButton, ModifierButton } from '@/features/terminals/key-bar/key-button';

import type { Examples } from '../catalog';
import { InLine, nothingHappens, type ShownProps, State } from '../example';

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

function IconButtons() {
  const shared = { icon: Pencil, onPress: nothingHappens };
  return (
    <InLine>
      {looks.map((look) => (
        <IconButton key={look} {...shared} look={look} label={`Change it, ${look}`} />
      ))}
      <IconButton {...shared} look="primary" large label="Larger" />
      <IconButton {...shared} look="secondary" forceStyle="press" label="Pressed" />
      <IconButton {...shared} look="secondary" busy label="Busy" />
      <IconButton {...shared} look="secondary" disabled label="Disabled" />
    </InLine>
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
    <View height="$12">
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
          <SheetButton icon="dismiss" onPress={nothingHappens}>
            Cancel
          </SheetButton>
          <SheetButton look="primary" icon="delete" onPress={nothingHappens}>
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
    icon: 'add',
    onCancel: nothingHappens,
    onSubmit: nothingHappens,
  } as const;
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

const holds = ['off', 'once', 'locked'] as const;

function CardButtons({ data }: ShownProps) {
  const label = data.items[0]?.title ?? '';
  return (
    <YStack gap="$3">
      <CardButton label={label} onPress={nothingHappens}>
        <Text>{data.line}</Text>
      </CardButton>
      <CardButton label={label} urgent onPress={nothingHappens}>
        <Text>Urgent</Text>
      </CardButton>
      <CardButton label={label} shown onPress={nothingHappens}>
        <Text>Shown beside the list</Text>
      </CardButton>
      <CardButton label={label} onPress={undefined}>
        <Text>Cannot be pressed</Text>
      </CardButton>
    </YStack>
  );
}

function SmallButtons({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      <State name="CopyButton">
        <InLine>
          <CopyButton label="Copy" text={data.line} />
          <CopyButton label="Copy" text={data.line} iconOnly />
        </InLine>
        <CopyRow label={data.labels[0] ?? ''} text={data.line} />
      </State>
      <State name="KeyButton and ModifierButton">
        <InLine>
          <KeyButton label="Escape" caption="Esc" onPress={nothingHappens} />
          {holds.map((hold) => (
            <ModifierButton
              key={hold}
              label="Control"
              caption="Ctrl"
              hold={hold}
              onPress={nothingHappens}
            />
          ))}
        </InLine>
      </State>
    </YStack>
  );
}

const say = (title: string) => () => showToast({ title: `${title} was pressed` });

function Groups({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      <ButtonGroup label="Change the note">
        <Button icon={Pencil} onPress={say('Edit')}>
          Edit
        </Button>
        <Button icon={Copy} onPress={say('Copy')}>
          Copy
        </Button>
        <Button icon={Trash2} aria-label="Delete the note" onPress={say('Delete')} />
      </ButtonGroup>
      <ButtonGroup label="With these names">
        {data.labels.slice(0, 4).map((label, index) => (
          <Button key={index} onPress={say(label)}>
            {label}
          </Button>
        ))}
      </ButtonGroup>
    </YStack>
  );
}

const DisabledGroup = () => (
  <ButtonGroup label="Not now">
    <Button disabled>Edit</Button>
    <Button disabled>Copy</Button>
  </ButtonGroup>
);

const BusyGroup = () => (
  <ButtonGroup label="One of them works">
    <Button busy>Edit</Button>
    <Button onPress={nothingHappens}>Copy</Button>
  </ButtonGroup>
);

const otherWays = [
  { name: 'copy', label: 'Save a copy', icon: Copy, run: say('Save a copy') },
  { name: 'later', label: 'Save later', run: say('Save later') },
  { name: 'away', label: 'Throw away', icon: Trash2, danger: true, run: say('Throw away') },
];

function SplitButtons({ data }: ShownProps) {
  const [first = ''] = data.labels;
  return (
    <YStack gap="$4">
      <SplitButton
        look="primary"
        icon={Save}
        more="Other ways to save"
        items={otherWays}
        onPress={say('Save')}
      >
        Save
      </SplitButton>
      <SplitButton more="Other ways" items={otherWays} onPress={say(first)}>
        {first}
      </SplitButton>
    </YStack>
  );
}

const DisabledSplitButton = () => (
  <SplitButton disabled more="Other ways, not now" items={otherWays} onPress={nothingHappens}>
    Save
  </SplitButton>
);

const BusySplitButton = () => (
  <SplitButton busy more="Other ways, soon" items={otherWays} onPress={nothingHappens}>
    Save
  </SplitButton>
);

const SplitButtonWithoutMore = () => (
  <SplitButton more="No other way" items={[]} onPress={nothingHappens}>
    Save
  </SplitButton>
);

const Toolbars = ({ data }: ShownProps) => (
  <YStack gap="$4">
    <Toolbar label="Change the picture">
      <IconButton label="Edit the picture" icon={Pencil} onPress={say('Edit')} />
      <IconButton label="Copy the picture" icon={Copy} onPress={say('Copy')} />
      <IconButton label="Delete the picture" icon={Trash2} onPress={say('Delete')} />
    </Toolbar>
    <Toolbar label="Buttons with these names" flexWrap="wrap">
      {data.labels.slice(0, 4).map((label, index) => (
        <Button key={index} look="outline" onPress={say(label)}>
          {label}
        </Button>
      ))}
    </Toolbar>
  </YStack>
);

const DisabledToolbar = () => (
  <Toolbar label="Nothing can be done now">
    <IconButton disabled label="Edit, not now" icon={Pencil} />
    <IconButton disabled label="Copy, not now" icon={Copy} />
  </Toolbar>
);

const BusyToolbar = () => (
  <Toolbar label="One button works">
    <IconButton busy label="Being saved" icon={Save} />
    <IconButton label="Copy meanwhile" icon={Copy} onPress={nothingHappens} />
  </Toolbar>
);

const page = 'https://example.com/help';

function Links({ data }: ShownProps) {
  return (
    <YStack gap="$2">
      <Link to={page}>{data.line}</Link>
      <Link external to={page}>
        {data.address}
      </Link>
      <Link onPress={nothingHappens}>Without an address</Link>
      <Text>
        {'In the middle of '}
        <Link inText to={page}>
          {data.line}
        </Link>
        {' and further words.'}
      </Text>
    </YStack>
  );
}

function WideButtons({ data }: ShownProps) {
  const [label = ''] = data.labels;
  return (
    <YStack gap="$2">
      {data.labels.slice(0, 4).map((words, index) => (
        <WideButton key={index} icon={Monitor} onPress={nothingHappens}>
          {words}
        </WideButton>
      ))}
      <WideButton icon={Monitor} disabled>
        {label}
      </WideButton>
      <WideButton icon={Monitor} busy>
        {label}
      </WideButton>
    </YStack>
  );
}

export const examples: Examples<'buttons'> = {
  Button: { Shown: Buttons },
  IconButton: { Shown: IconButtons },
  HeaderButton: { Shown: HeaderButtons },
  FloatingButtons: { Shown: Floating },
  SheetButtons: { Shown: ButtonsOfSheets },
  FormButtons: { Shown: ButtonsOfForms },
  WideButton: { Shown: WideButtons },
  ButtonGroup: {
    Shown: Groups,
    states: {
      disabled: DisabledGroup,
      busy: BusyGroup,
      error: 'what failed is said beside the group, as with every button',
      empty: 'a group without buttons is not drawn by its page',
    },
  },
  SplitButton: {
    Shown: SplitButtons,
    states: {
      disabled: DisabledSplitButton,
      busy: BusySplitButton,
      error: 'what failed is said beside the button, as with every button',
      empty: SplitButtonWithoutMore,
    },
  },
  Toolbar: {
    Shown: Toolbars,
    states: {
      disabled: DisabledToolbar,
      busy: BusyToolbar,
      error: 'what failed is said beside the bar, as with every button',
      empty: 'a bar without buttons is not drawn by its page',
    },
  },
  Link: {
    Shown: Links,
    states: {
      disabled: () => (
        <Link disabled to={page}>
          Not now
        </Link>
      ),
      busy: () => (
        <Link busy to={page}>
          Being opened
        </Link>
      ),
      error: 'a message says when a page did not open',
      empty: () => <Link to={page}>{''}</Link>,
    },
  },
  CardButton: { Shown: CardButtons },
  'Small buttons': { Shown: SmallButtons },
};
