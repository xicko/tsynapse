export const familiesOfComponents = {
  regex: String.raw`^\.\.?/(choices|content|dates|fields|popover|show)/`,
  message:
    'Every page loads this file at the start, so it takes nothing from a family of components.',
};

export const namesOfSheets = {
  name: '@lodev09/react-native-true-sheet',
  message: 'Take what belongs to sheets from @tsynapse/ui/sheets.',
};

export const featuresOfTheApp = {
  regex: '^(@|\\.\\.)/features/',
  message:
    'What several pages use knows none of them. Move this part to @/components, or move the file to its feature.',
};

export const partsOfTamagui = {
  name: 'tamagui',
  importNames: ['Accordion', 'Avatar', 'Checkbox', 'RadioGroup', 'Separator', 'Spinner', 'Switch'],
  message:
    'Use `Waiting`, `Line`, `Avatar`, `Accordion`, `Checkbox`, `ChoiceList` or `Switch` of `@tsynapse/ui`. They bring the name, the look and the calm.',
};

export const statesByHand = {
  name: '@tsynapse/ui',
  importNames: ['ErrorState', 'OfflineState', 'StaleNotice'],
  message:
    'What the hub answers is shown with QueryView, QueryList or SavedDataNotes of @/queries. They also say that the hub is away and how old the data is.',
};
