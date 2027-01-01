import {
  CalendarDays,
  ChartColumn,
  MessageSquareWarning,
  MessagesSquare,
  MousePointerClick,
  PanelBottomOpen,
  PanelsTopLeft,
  Rows3,
  TextCursorInput,
  ToggleRight,
  Type,
  Wind,
} from '@tamagui/lucide-icons';

import type { Example } from './example';

export type Component = {
  readonly name: string;
  readonly also?: readonly string[];
  readonly of?: string;
  readonly words?: string;
};

type Category = {
  readonly id: string;
  readonly title: string;
  readonly inside: string;
  readonly icon: typeof Type;
  readonly components: readonly Component[];
};

const catalog = [
  {
    id: 'buttons',
    title: 'Buttons',
    inside: 'Words, pictures, groups, links',
    icon: MousePointerClick,
    components: [
      { name: 'Button', words: 'press action submit cta' },
      { name: 'IconButton', also: ['HintHost'], words: 'tooltip picture only' },
      { name: 'AnswerButton', words: 'allow deny always request approval question' },
      { name: 'QuietButton', words: 'text button icon ghost link inline' },
      { name: 'QuietActions', words: 'message actions row overflow more menu' },
      { name: 'HeaderButton', words: 'app bar navbar top' },
      { name: 'FloatingButtons', also: ['FloatingButton'], words: 'fab floating action' },
      { name: 'SheetButtons', also: ['SheetButton'], words: 'dialog footer actions' },
      { name: 'FormButtons', words: 'submit save cancel' },
      { name: 'WideButton', words: 'full width block' },
      { name: 'DeleteButton', words: 'remove trash bin danger destructive' },
      { name: 'StopButton', words: 'end cancel abort' },
      { name: 'CardActions', also: ['CardAction', 'CardDelete'], words: 'card footer row' },
      { name: 'ButtonGroup', words: 'joined' },
      { name: 'SplitButton', words: 'caret dropdown' },
      { name: 'Toolbar', words: 'action bar' },
      { name: 'Link', words: 'anchor url hyperlink' },
      { name: 'CopyButton', also: ['QuietCopy', 'CopyRow', 'CommandToCopy'], words: 'clipboard' },
      { name: 'CardButton', of: 'agents' },
      { name: 'Small buttons', of: 'terminals', words: 'keys' },
    ],
  },
  {
    id: 'fields',
    title: 'Fields',
    inside: 'Text, numbers, codes, search',
    icon: TextCursorInput,
    components: [
      { name: 'TextField', words: 'input typing' },
      { name: 'TextBox', words: 'textarea multiline input' },
      { name: 'MultilineField', of: 'agents', words: 'textarea composer input' },
      { name: 'SearchField', words: 'find filter input' },
      { name: 'SearchLine', words: 'find command palette' },
      { name: 'SecretField', words: 'password token hidden input' },
      { name: 'NumberField', words: 'stepper counter quantity spinbutton input' },
      { name: 'CodeField', words: 'otp pin one-time password verification' },
      { name: 'FieldWithEnd', words: 'input group addon suffix' },
      { name: 'FieldNote', words: 'hint error helper validation' },
    ],
  },
  {
    id: 'choices',
    title: 'Choices',
    inside: 'Switches, chips, lists, sliders',
    icon: ToggleRight,
    components: [
      { name: 'Switch', words: 'toggle on off' },
      { name: 'SwitchRow', words: 'toggle setting' },
      { name: 'ToggleTrack', words: 'switch' },
      { name: 'Checkbox', words: 'tick' },
      { name: 'Radio', words: 'option' },
      { name: 'RadioTile', words: 'option card' },
      { name: 'ColorSpots', words: 'color picker swatch palette' },
      { name: 'ChoiceList', words: 'radio options select' },
      { name: 'ChoiceGroup', also: ['MultiChoiceGroup'], words: 'radio options' },
      { name: 'Segments', words: 'segmented control' },
      { name: 'ToggleButton', words: 'pressed' },
      { name: 'Chip', words: 'tag pill filter' },
      { name: 'ChipGroup', words: 'tags pills filters' },
      { name: 'SelectField', words: 'dropdown picker listbox' },
      {
        name: 'Combobox',
        also: ['ComboboxSheet'],
        words: 'dropdown select autocomplete typeahead',
      },
      { name: 'ComboboxOfSeveral', words: 'dropdown multiselect tags' },
      { name: 'Slider', words: 'range' },
      { name: 'RangeSlider', words: 'from to two thumbs' },
      { name: 'TileChoice', words: 'quick settings android' },
    ],
  },
  {
    id: 'dates',
    title: 'Dates and times',
    inside: 'Days, hours, spans, calendars',
    icon: CalendarDays,
    components: [
      { name: 'DateField', also: ['PickerSheet'], words: 'day datepicker' },
      { name: 'TimeField', words: 'hour timepicker' },
      { name: 'MomentField', words: 'datetime day hour' },
      { name: 'DateSpanField', words: 'range period' },
      { name: 'TimeSpanField', words: 'range period' },
      { name: 'MomentSpanField', words: 'datetime range period' },
      { name: 'DaysField', words: 'several dates' },
      { name: 'MonthField', words: 'monthpicker' },
      { name: 'Calendar', words: 'datepicker month' },
      { name: 'SpanCalendar', words: 'datepicker range' },
      { name: 'DaysCalendar', words: 'datepicker several' },
      { name: 'Months', words: 'monthpicker year' },
      { name: 'Clock', words: 'timepicker hours minutes' },
    ],
  },
  {
    id: 'rows',
    title: 'Rows and cards',
    inside: 'Lists, sections, facts, lines',
    icon: Rows3,
    components: [
      { name: 'Row', also: ['Group'], words: 'list item cell' },
      {
        name: 'InfoRow',
        also: ['BelowRow', 'RowPicture', 'RoomForPictures'],
        words: 'list item setting',
      },
      { name: 'RowButton', words: 'list item' },
      { name: 'GroupPart', words: 'list item' },
      { name: 'Name', words: 'truncate ellipsis' },
      { name: 'Section', also: ['WithInfo'], words: 'heading' },
      { name: 'Card', words: 'panel box surface' },
      { name: 'Facts', also: ['Fact'], words: 'description key value' },
      { name: 'ActionLine', words: 'callout' },
      { name: 'SwipeAway', words: 'delete dismiss' },
      { name: 'Line', also: ['LinedRow'], words: 'divider separator rule' },
      { name: 'FactSection', also: ['FactRow'], of: 'devices', words: 'description key value' },
      { name: 'FileRow', of: 'files' },
      { name: 'Shadows', of: 'the theme', words: 'elevation' },
    ],
  },
  {
    id: 'tabs',
    title: 'Tabs and pages',
    inside: 'Tabs, steps, parts that fold',
    icon: PanelsTopLeft,
    components: [
      { name: 'PageTabs', also: ['InsteadOfTabs', 'LendingHead'], words: 'tab bar' },
      { name: 'Breadcrumb', words: 'path trail navigation' },
      { name: 'Pagination', words: 'pager next previous' },
      { name: 'PageDots', words: 'pager indicator' },
      { name: 'Carousel', words: 'slider slideshow swipe' },
      { name: 'Accordion', words: 'collapse expand disclosure' },
      { name: 'Fold', also: ['FoldHead', 'FoldArrow'], words: 'collapse expand disclosure' },
      { name: 'ShowMore', words: 'expand read more' },
      { name: 'FirstRows', words: 'expand show all' },
      { name: 'PageColumn', words: 'container width layout' },
      { name: 'GivingWay', words: 'scroll shrink layout' },
    ],
  },
  {
    id: 'charts',
    title: 'Tables and charts',
    inside: 'Tables, lines, bars, progress',
    icon: ChartColumn,
    components: [
      { name: 'DataTable', words: 'grid columns sort' },
      { name: 'Sideways', words: 'horizontal scroll overflow wide' },
      { name: 'LineChart', words: 'graph plot' },
      { name: 'BarChart', words: 'graph histogram' },
      { name: 'ThinLine', words: 'sparkline graph' },
      { name: 'ProgressBar', words: 'loading percent' },
      { name: 'ProgressRing', words: 'circular donut percent' },
      { name: 'Meter', words: 'gauge usage' },
      { name: 'DivisionBar', of: 'agents', words: 'stacked share' },
      { name: 'LimitBars', of: 'agents', words: 'quota usage' },
      { name: 'RoomRing', of: 'agents', words: 'context donut' },
      { name: 'BatteryBar', of: 'devices', words: 'charge' },
      { name: 'LevelMark', of: 'devices', words: 'battery charge' },
      { name: 'VitalRow', of: 'devices', words: 'processor memory sparkline' },
    ],
  },
  {
    id: 'messages',
    title: 'Messages and states',
    inside: 'Toasts, loading, empty, offline',
    icon: MessageSquareWarning,
    components: [
      { name: 'showToast', also: ['ToastHost'], words: 'snackbar notification' },
      { name: 'Notice', also: ['Failure'], words: 'alert banner callout' },
      { name: 'Problem', words: 'alert error text' },
      { name: 'StaleNotice', words: 'old data banner' },
      { name: 'LoadingState', words: 'spinner loader' },
      { name: 'Waiting', words: 'spinner loader activity indicator' },
      { name: 'SendingLine', words: 'progress pending message' },
      {
        name: 'Skeleton',
        also: ['SkeletonText', 'LoadingShape'],
        words: 'placeholder shimmer loading',
      },
      {
        name: 'SkeletonRows',
        also: ['SkeletonGroup', 'SkeletonHeading', 'SkeletonRow'],
        words: 'placeholder shimmer loading',
      },
      { name: 'SkeletonCard', also: ['SkeletonButton'], words: 'placeholder shimmer loading' },
      { name: 'EmptyState', words: 'blank nothing' },
      { name: 'EmptyPage', words: 'blank nothing cat' },
      { name: 'ErrorState', words: 'failed retry' },
      { name: 'OfflineState', words: 'no connection network' },
      { name: 'NeedsUpdate', words: 'outdated version' },
    ],
  },
  {
    id: 'sheets',
    title: 'Sheets and menus',
    inside: 'Dialogs, questions, popovers',
    icon: PanelBottomOpen,
    components: [
      { name: 'BottomSheet', words: 'modal dialog drawer popup' },
      { name: 'confirm', also: ['ConfirmSheet'], words: 'modal alert dialog question' },
      {
        name: 'showMenu',
        also: ['menuTrigger', 'MenuHost', 'MenuSheet'],
        words: 'context dropdown right click action sheet',
      },
      { name: 'Popover', words: 'flyout popup dropdown' },
    ],
  },
  {
    id: 'marks',
    title: 'Text and marks',
    inside: 'Letters, keys, badges, dots, faces',
    icon: Type,
    components: [
      { name: 'Text', also: ['TextPart'], words: 'typography font size' },
      { name: 'PlainText', words: 'hidden letters code' },
      { name: 'Keys', words: 'keyboard shortcut kbd' },
      { name: 'Badge', words: 'tag label pill count' },
      { name: 'StatusDot', words: 'presence online' },
      { name: 'StateRing', words: 'status working done' },
      { name: 'ChosenMark', words: 'check tick selected' },
      { name: 'Avatar', words: 'profile initials face' },
      { name: 'PlatformIcon', words: 'windows apple android linux logo' },
      { name: 'Icon sizes', of: 'the theme', words: 'pictures' },
      { name: 'FileBadge', also: ['IconBadge'], of: 'files' },
      { name: 'AppIcon', of: 'notifications' },
      { name: 'Character', of: 'devices and empty pages', words: 'animal face' },
      { name: 'DeviceMark', of: 'devices' },
      { name: 'OnlineBadge', of: 'devices', words: 'status presence' },
    ],
  },
  {
    id: 'agents',
    title: 'Agents and chats',
    inside: 'Answers, steps, changes, cards',
    icon: MessagesSquare,
    components: [
      { name: 'SessionCard', of: 'agents' },
      { name: 'StateLine', of: 'agents', words: 'status' },
      { name: 'AnswerText', of: 'agents', words: 'markdown' },
      { name: 'FoldableText', of: 'agents', words: 'collapse read more' },
      { name: 'StepRow', of: 'agents', words: 'tool call' },
      { name: 'LetterRow', of: 'agents', words: 'message' },
      { name: 'DiffView', of: 'agents', words: 'changes code' },
      { name: 'PageCard', of: 'agents', words: 'preview' },
      { name: 'PictureCard', of: 'agents', words: 'image' },
      { name: 'SessionTasks', of: 'agents', words: 'todo checklist' },
      { name: 'NoteBubble', of: 'notes', words: 'chat message' },
    ],
  },
  {
    id: 'movement',
    title: 'Movement',
    inside: 'Opening, swapping, rolling, fading',
    icon: Wind,
    components: [
      { name: 'Reveal', words: 'collapse expand animation' },
      { name: 'SmoothHeight', words: 'resize animation' },
      { name: 'Swap', words: 'crossfade transition animation' },
      { name: 'RollingText', words: 'ticker number animation' },
      { name: 'FadeIn', words: 'transition animation' },
      { name: 'SteadyCaption', words: 'width animation' },
      { name: 'ScrollingBody', words: 'scroll area' },
      { name: 'Fades', of: 'the theme', words: 'opacity disabled' },
    ],
  },
] as const satisfies readonly Category[];

type Entry = (typeof catalog)[number];
export type CategoryId = Entry['id'];

type NameIn<Id extends CategoryId> = Extract<Entry, { id: Id }>['components'][number]['name'];

export type Examples<Id extends CategoryId> = Readonly<Record<NameIn<Id>, Example>>;
export type SomeExamples<Id extends CategoryId> = Partial<Examples<Id>>;

export type KnownCategory = Category & { readonly id: CategoryId };

export const categories: readonly KnownCategory[] = catalog;

export const categoryOf = (id: string) => categories.find((category) => category.id === id);
