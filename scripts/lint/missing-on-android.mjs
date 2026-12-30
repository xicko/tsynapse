const notInTests = 'Tests and browsers do not show it.';

export const missingOnAndroid = [
  {
    property: 'toSorted',
    message: `Hermes has no toSorted, so the page stops working on phones. ${notInTests} Sort a copy: [...list].sort().`,
  },
  {
    object: 'Array',
    property: 'fromAsync',
    message: `Hermes has no Array.fromAsync, so the page stops working on phones. ${notInTests}`,
  },
  ...[
    'DisplayNames',
    'DurationFormat',
    'ListFormat',
    'Locale',
    'PluralRules',
    'RelativeTimeFormat',
    'Segmenter',
  ].map((property) => ({
    object: 'Intl',
    property,
    message: `Hermes on Android has no Intl.${property}, so the page ends the app there. ${notInTests}`,
  })),
];
