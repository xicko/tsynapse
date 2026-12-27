import { readFileSync } from 'node:fs';

import { defineConfig, globalIgnores } from 'eslint/config';
import query from '@tanstack/eslint-plugin-query';
import expo from 'eslint-config-expo/flat.js';
import typescript from 'typescript-eslint';

import { markedTexts } from './scripts/lint/marked-texts.mjs';
import { noBareValues } from './scripts/lint/no-bare-values.mjs';
import { picturesInRows } from './scripts/lint/pictures-in-rows.mjs';
import { sentencesInParts } from './scripts/lint/sentences-in-parts.mjs';

const typescriptFiles = ['**/*.{ts,tsx}'];
const values = new URL('packages/ui/src/theme/values.json', import.meta.url);
const designRules = {
  ...noBareValues(JSON.parse(readFileSync(values, 'utf8'))),
  ...picturesInRows,
};
const partsOfTheApps = ['apps/mobile/src/**/*.{ts,tsx}', 'packages/ui/src/**/*.{ts,tsx}'];
const tests = ['**/*.test.*', '**/testing/**'];

const textsWith = (words, message, within = '') =>
  [
    `${within}Literal[value=/${words}/]`,
    `${within}TemplateElement[value.raw=/${words}/]`,
    `${within}JSXText[value=/${words}/]`,
  ].map((selector) => ({ selector, message }));

const names = [
  'Allow|Android|Anthropic|Bark|Claude|Code|Codex|December|Desktop|Disturb|Do|English|Enter|February|Files',
  'Git|Google|Homebrew|Linux|Mac|Mongolian|Not|Play|Remote|Startup|Stop|Store|Tab|Tailscale|Wake|Wi',
].join('|');

const words = [
  ...sentencesInParts,
  ...textsWith(
    '\\b([Tt]he|[Ii]ts|[Aa]|[Tt]his) node\\b|\\btsyn (?!install|uninstall|copy)|\\btsyn[.,]( |$)|TSYN_',
    'People see tsynapse on a computer, not a node or tsyn. For the owner of the hub, name the command of hub.sh.',
  ),
  ...textsWith(
    'older version of tsynapse|older than this app|^The hub needs an update$',
    'Use NeedsUpdate or the words of @/hub/needs-update. Nobody has to read what the older version cannot do.',
  ),
  ...textsWith(
    '^(The|These|This|What|Its|Your) [^.:]*(could not be [a-z]+|did not open)\\b',
    'What failed begins with "Could not", as in "Could not open the file".',
  ),
  {
    selector:
      'JSXOpeningElement[name.name=/^(Row|SwitchRow|DesktopSwitch)$/] > JSXAttribute[name.name=/^(hint|detail|note)$/] :matches(Literal[value=/^.{41}/], TemplateElement[value.raw=/^.{41}/])',
    message:
      'The line below a row has at most 40 letters. Leave it out unless somebody would do something wrong, lose something or pay without it. More belongs in the sheet of the info icon, see explained/facts.ts.',
  },
  ...textsWith(
    '^\\s*(?:\\S\\s*){51}',
    'A Hint has about 60 letters at most, 50 without the spaces. Say only what somebody would do wrong without it. More belongs in the sheet of the info icon, see explained/facts.ts.',
    'JSXElement[openingElement.name.name="Hint"] ',
  ),
  ...textsWith(
    `^\\s*(?=[\\w’',-]+( [\\w’',-]+)+[?…]?\\s*$)[A-Z].* (?!(${names})\\b)[A-Z][a-z]+\\b`,
    'Only the first word of a title, a label or a button has a capital, and names have theirs. Is the word the name of a product, a key or a button of another program? Then add it to `names`.',
  ),
  ...textsWith(
    '^(?=[^{]*$)(?=\\s*(?:\\S+\\s+){12})\\s*(?:\\S\\s*){101}',
    'A text of the app has about 120 letters at most, 100 without the spaces. Say it in one or two short sentences, or move it into the sheet of the info icon, see explained/facts.ts.',
  ),
];

const familiesOfComponents = {
  regex: String.raw`^\.\.?/(choices|content|dates|fields|popover|show)/`,
  message:
    'Every page loads this file at the start, so it takes nothing from a family of components.',
};
const bareFields = {
  message:
    'Use a field of @tsynapse/ui, such as TextField, TextBox or SearchField. It brings the label, the error and the protection of typed text.',
};
const namesOfSheets = {
  name: '@lodev09/react-native-true-sheet',
  message: 'Take what belongs to sheets from @tsynapse/ui/sheets.',
};
const statesByHand = {
  name: '@tsynapse/ui',
  importNames: ['ErrorState', 'OfflineState', 'StaleNotice'],
  message:
    'What the hub answers is shown with QueryView, QueryList or SavedDataNotes of @/queries. They also say that the hub is away and how old the data is.',
};
const doesNotAskTheHub = [
  'apps/mobile/src/features/files/view/document/document-pages.tsx',
  'apps/mobile/src/features/gallery/examples/messages.tsx',
  'apps/mobile/src/features/page-view/{noisy-page,page-frame}.tsx',
  'apps/mobile/src/features/services/services-screen.tsx',
];
const looks = [
  {
    selector:
      'CallExpression:matches([callee.name=/^(withSpring|springify)$/], [callee.property.name=/^(withSpring|springify)$/])',
    message:
      'Nothing here moves like a spring. Use withTiming with motion and settle of @tsynapse/ui.',
  },
  {
    selector:
      "JSXOpeningElement:matches([name.name=/(Button|Tab|Choice|Segment|Chip)$/], [name.property.name=/(Button|Tab|Choice|Segment|Chip)$/]) > JSXAttribute[name.name='rounded'][value.value='$round']",
    message: "Buttons, tabs and choices have small corners. Use rounded='$4'.",
  },
  {
    selector:
      "JSXAttribute[name.name='placeholder'][value.value=/^(\\d{4}-\\d{2}-\\d{2}|\\d{1,2}:\\d{2})$/]",
    message:
      'A day or a time is chosen, not only typed. Use DateField or TimeField of @tsynapse/ui.',
  },
];

const drawnByHand = [
  {
    selector:
      ":matches(JSXAttribute[name.name='role'], Property[key.name='role']) Literal[value=/^(radio|radiogroup|checkbox|switch)$/]",
    message:
      'Use `ChoiceGroup`, `ChoiceList`, `Checkbox` or `Switch`. They bring the arrow keys and the name of the group.',
  },
];

const foldedByHand = [
  {
    selector:
      ":matches(JSXAttribute[name.name='aria-expanded'], Property[key.value='aria-expanded'])",
    message:
      'Use `Fold`, `FoldHead`, `Accordion` or `ShowMore`. They bring one arrow, the smooth height and the words.',
  },
];
const bareText = [
  {
    selector:
      "ImportDeclaration[source.value='tamagui'] > ImportSpecifier[imported.name=/^(Text|SizableText|Paragraph|Heading|H[1-6])$/]",
    message:
      'Use Text of @tsynapse/ui, which has a size and its line height, with role="heading" for a heading, or TextPart inside of a text.',
  },
];
const silentOnPhones = [
  {
    selector:
      "JSXOpeningElement[name.name=/^(View|XStack|YStack)$/]:not(:has(> JSXAttribute[name.name='aria-label'])) > JSXAttribute:matches([name.name='role'][value.value=/^(status|alert)$/], [name.name='aria-live'][value.value=/^(polite|assertive)$/])",
    message:
      'A phone does not say what appears in here. Use Spoken of @tsynapse/ui, or a Text with this role.',
  },
];
const opensNoFold = [
  'apps/mobile/src/components/app-error-boundary.tsx',
  'apps/mobile/src/features/agents/{beside/beside-buttons,live/activity}.tsx',
  'apps/mobile/src/features/agents/{opinions/opinion-row,questions/ask-box}.tsx',
  'apps/mobile/src/features/agents/sessions/steps/step-row.tsx',
  'apps/mobile/src/features/agents/{suggestions/use-suggestions.ts,todos/todo-card.tsx}',
  'apps/mobile/src/features/panel/panel-list.web.tsx',
  'apps/mobile/src/palette/palette.web.tsx',
  'packages/ui/src/{dates/parts/month-head,fields/search-line,popover/popover}.tsx',
];

const partsOfTamagui = {
  name: 'tamagui',
  importNames: ['Accordion', 'Avatar', 'Checkbox', 'RadioGroup', 'Separator', 'Spinner', 'Switch'],
  message:
    'Use `Waiting`, `Line`, `Avatar`, `Accordion`, `Checkbox`, `ChoiceList` or `Switch` of `@tsynapse/ui`. They bring the name, the look and the calm.',
};

const layout =
  '/^(all|(min|max)?-?(width|height)|top|right|bottom|left|start|end|inset|gap|lineHeight|letterSpacing|border.*Width|(flex|margin|padding|font|row|column).*)$/i';
const inMotion = '[key.name=/^(transitionDuration|animationDuration)$/]';

const outsideOfJavaScript = [
  {
    selector:
      "ImportDeclaration[source.value='react-native'] > ImportSpecifier[imported.name=/^(Animated|LayoutAnimation|PanResponder)$/]",
    message:
      'Move with a CSS transition of Reanimated or with withTiming, and follow a finger with react-native-gesture-handler.',
  },
  {
    selector:
      'ImportDeclaration[source.value=/^react-native-(reanimated|worklets)$/] > ImportSpecifier[imported.name=/^(runOnJS|runOnUI)$/]',
    message: 'Use scheduleOnRN and scheduleOnUI of react-native-worklets.',
  },
];
const underTheFinger = [
  {
    selector: 'Property[key.name=/^(disableReanimated|runOnJS)$/][value.value=true]',
    message:
      'This follows the finger through JavaScript. Keep the place in a shared value and tell React with scheduleOnRN.',
  },
];
const withoutLayout = [
  {
    selector: `:matches(Property[key.name=/^(transitionProperty|animateOnly)$/], JSXAttribute[name.name='animateOnly']) Literal[value=${layout}]`,
    message:
      'Each frame would lay the page out again. Move transform or opacity, or use Reveal for a height.',
  },
  {
    selector:
      "JSXOpeningElement:has(> JSXAttribute[name.name='animation']):not(:has(> JSXAttribute[name.name='animateOnly']))",
    message: "Name what moves, for example animateOnly={['opacity']}.",
  },
];
const lessMotion = [
  {
    selector: `Program:not(:has(ImportSpecifier[imported.name='useReducedMotion'])) :matches(Property${inMotion}, JSXAttribute[name.name='transition'])`,
    message: 'Ask useReducedMotion of Reanimated first, and take no time when it says so.',
  },
  {
    selector:
      "Property:matches([key.name='animated'][value.value=true], [key.name='animation'][value.type='Literal'][value.value!='none'])",
    message: 'Ask useReducedMotion of Reanimated first, and do not move when it says so.',
  },
];

const casts = [
  {
    selector:
      ":matches(TSAsExpression[typeAnnotation.type='TSNeverKeyword'], TSAsExpression[expression.type='TSAsExpression'][expression.typeAnnotation.type='TSUnknownKeyword'])",
    message:
      'This cast ends the type check. Give the value its real type, or ask what it is with a type guard.',
  },
];

const comparisons = [
  {
    selector:
      "BinaryExpression[operator=/^[!=]==?$/][left.callee.object.name='JSON'][right.callee.object.name='JSON']",
    message:
      'The same values in another order would count as different. Use shallow of zustand/shallow.',
  },
];

const wholeStore =
  'This draws the component again with each change of the store. Take only what it shows: useThemeStore((state) => state.choice).';
const stores = [
  {
    selector: 'CallExpression[callee.name=/^use\\w+Store$/][arguments.length=0]',
    message: wholeStore,
  },
  { selector: "CallExpression[callee.name='useStore'][arguments.length=1]", message: wholeStore },
  {
    selector:
      "VariableDeclarator[id.name=/^use/][id.name!=/Store$/]:matches([init.callee.name='create'], [init.callee.callee.name='create'])",
    message: 'End the name of a store with Store. The rule for reading one goes by it.',
  },
];
const typeFromOptions =
  'Nothing checks this type. Take the key from the queryOptions of the query, as settingsOptions(api).queryKey does. It knows what the query holds.';
const keysOfQueries = [
  '[typeArguments]',
  '[arguments.0.object.name=/Keys$/]',
  '[arguments.0.callee.object.name=/Keys$/]',
].map((written) => ({
  selector: `CallExpression[callee.property.name=/^[gs]etQueryData$/]${written}`,
  message: typeFromOptions,
}));
const code = [...casts, ...comparisons, ...stores, ...keysOfQueries];

const movesWhatIsBeside = [
  'apps/mobile/src/features/agents/suggestions/suggestion-list.tsx',
  'apps/mobile/src/navigation/{sidebar.tsx,use-title-place.ts}',
  'apps/mobile/src/navigation/{details/list-and-details,side-panel/side-panel,split/split-view}.tsx',
  'packages/ui/src/components/reveal.tsx',
];
const isAskedAbove = ['packages/ui/src/motion/{rolling-rows,turning.web}.tsx'];

const forbid = (...groups) => ({
  'no-restricted-syntax': ['error', ...looks, ...groups.flat()],
});
const movement = [outsideOfJavaScript, underTheFinger, withoutLayout, lessMotion];

const missingOnAndroid = [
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
  message: `Hermes on Android has no Intl.${property}, so the page ends the app there. Tests and browsers do not show it.`,
}));

export default defineConfig([
  globalIgnores(['**/dist/**', '**/.expo/**', '**/android/**', '**/ios/**', '**/*.d.ts']),
  expo,
  {
    files: typescriptFiles,
    extends: [typescript.configs.strictTypeChecked],
    languageOptions: { parserOptions: { projectService: true } },
    rules: {
      '@typescript-eslint/consistent-type-imports': 'error',
      '@typescript-eslint/no-confusing-void-expression': ['error', { ignoreArrowShorthand: true }],
      '@typescript-eslint/no-floating-promises': [
        'error',
        { allowForKnownSafeCalls: [{ from: 'package', name: 'test', package: 'node:test' }] },
      ],
      '@typescript-eslint/no-empty-object-type': [
        'error',
        { allowInterfaces: 'with-single-extends' },
      ],
      '@typescript-eslint/restrict-template-expressions': ['error', { allowNumber: true }],
      '@typescript-eslint/switch-exhaustiveness-check': 'error',
    },
  },
  {
    files: typescriptFiles,
    extends: [query.configs['flat/recommended']],
    rules: {
      '@tanstack/query/exhaustive-deps': [
        'error',
        { allowlist: { variables: ['api', 'queryClient'] } },
      ],
      '@tanstack/query/no-rest-destructuring': 'error',
    },
  },
  {
    files: ['**/sessions/timeline.ts', '**/queries/use-feed.ts'],
    rules: { '@tanstack/query/exhaustive-deps': 'off' },
  },
  {
    linterOptions: { reportUnusedDisableDirectives: 'error', noInlineConfig: true },
    rules: {
      'no-console': 'error',
      ...forbid(),
    },
  },
  {
    files: partsOfTheApps,
    ignores: ['packages/ui/src/sheets/**'],
    rules: { 'no-restricted-imports': ['error', { paths: [namesOfSheets] }] },
  },
  {
    files: [
      'packages/ui/src/{*,{components,hint,menu,motion,scrollbar,theme,toast}/**/*}.{ts,tsx}',
    ],
    rules: {
      'no-restricted-imports': [
        'error',
        { paths: [namesOfSheets], patterns: [familiesOfComponents] },
      ],
    },
  },
  {
    files: ['apps/mobile/src/**/*.{ts,tsx}'],
    rules: { 'no-restricted-imports': ['error', { paths: [namesOfSheets, partsOfTamagui] }] },
  },
  {
    files: ['apps/mobile/src/**/*.{ts,tsx}'],
    ignores: ['**/*.test.{ts,tsx}', '**/*.test.web.tsx', 'apps/mobile/src/components/copy-text.ts'],
    rules: {
      '@typescript-eslint/no-restricted-imports': [
        'error',
        {
          paths: [
            {
              name: 'expo-clipboard',
              importNames: ['setStringAsync'],
              message:
                'Use copyText or putInClipboard from @/components/copy-text. They hide a secret from the preview of Android and from the keyboard.',
            },
            { name: 'tamagui', importNames: ['Input', 'TextArea'], ...bareFields },
            {
              name: 'react-native',
              importNames: ['TextInput'],
              allowTypeImports: true,
              ...bareFields,
            },
          ],
        },
      ],
    },
  },
  {
    files: ['packages/ui/src/sheets/**'],
    rules: { 'no-restricted-imports': ['error', { patterns: [familiesOfComponents] }] },
  },
  {
    files: ['apps/mobile/src/features/**/*.tsx'],
    ignores: [...tests, ...doesNotAskTheHub],
    rules: {
      'no-restricted-imports': ['error', { paths: [namesOfSheets, partsOfTamagui, statesByHand] }],
    },
  },
  {
    files: partsOfTheApps,
    ignores: [...tests, '**/theme/**'],
    plugins: { design: { rules: designRules } },
    rules: Object.fromEntries(Object.keys(designRules).map((name) => [`design/${name}`, 'error'])),
  },
  { files: partsOfTheApps, ignores: [...tests, '**/gallery/**'], extends: [markedTexts] },
  {
    files: ['**/scripts/**', 'deploy/**'],
    languageOptions: { globals: { __dirname: 'readonly', Buffer: 'readonly' } },
    rules: { 'expo/no-env-var-destructuring': 'off', 'no-console': 'off' },
  },
  { files: typescriptFiles, rules: forbid(code, drawnByHand, foldedByHand, ...movement) },
  { files: [...tests, '**/jest/**'], rules: forbid(...movement) },
  {
    files: partsOfTheApps,
    ignores: [...tests, '**/hub/needs-update.ts'],
    rules: forbid(words, bareText, silentOnPhones, code, drawnByHand, foldedByHand, ...movement),
  },
  {
    files: opensNoFold,
    rules: forbid(words, bareText, silentOnPhones, code, drawnByHand, ...movement),
  },
  {
    files: [
      'packages/ui/src/{choices,components,show}/**/*.tsx',
      'packages/ui/src/dates/parts/choice-grid.tsx',
      'packages/ui/src/fields/parts/listed-line.tsx',
    ],
    ignores: tests,
    rules: forbid(words, bareText, silentOnPhones, code, ...movement),
  },
  {
    files: movesWhatIsBeside,
    rules: forbid(
      words,
      bareText,
      silentOnPhones,
      code,
      drawnByHand,
      foldedByHand,
      outsideOfJavaScript,
      underTheFinger,
      lessMotion,
    ),
  },
  {
    files: isAskedAbove,
    rules: forbid(
      words,
      bareText,
      silentOnPhones,
      code,
      outsideOfJavaScript,
      underTheFinger,
      withoutLayout,
    ),
  },
  {
    files: ['**/*.test.tsx'],
    rules: forbid({
      selector: "CallExpression[callee.name='waitFor'] MemberExpression[property.name='toBeNull']",
      message:
        'Each failed try prints the whole screen, which takes seconds. Use .not.toBeOnTheScreen() here.',
    }),
  },
  {
    files: ['apps/mobile/src/**/*.{ts,tsx}'],
    ignores: ['**/*.test.{ts,tsx}', '**/*.test.web.tsx', 'apps/mobile/src/sheets/open-sheet.ts'],
    rules: {
      'no-restricted-properties': [
        'error',
        {
          object: 'SheetManager',
          property: 'show',
          message:
            'Use openSheet from @/sheets/open-sheet. It closes the sheet that is open, because two sheets on top of each other lose the reader. See docs/architecture/places.md.',
        },
        ...missingOnAndroid,
      ],
    },
  },
  {
    files: ['packages/ui/src/**/*.{ts,tsx}'],
    ignores: ['**/*.test.{ts,tsx}', '**/*.test.web.tsx', '**/*.web.{ts,tsx}'],
    rules: { 'no-restricted-properties': ['error', ...missingOnAndroid] },
  },
  {
    files: ['apps/mobile/src/**/*.{ts,tsx}'],
    ignores: ['**/testing/**', '**/hub/hub-fetch.ts', '**/licenses/own-list.web.ts'],
    rules: {
      'no-restricted-globals': [
        'error',
        {
          name: 'fetch',
          message:
            'Ask the hub through `useHub().api` of @tsynapse/api. It knows each route with its types, the address and the limit of time.',
        },
      ],
    },
  },
  {
    files: ['apps/mobile/src/**/*-sheet.tsx'],
    rules: forbid(words, bareText, silentOnPhones, code, foldedByHand, ...movement, {
      selector: 'Identifier[name=/^(fetchNextPage|FeedList|GroupedList|QueryList)$/]',
      message:
        'A list that grows is a page with an address, not a sheet. See docs/architecture/places.md.',
    }),
  },
  {
    files: ['**/jest/**'],
    languageOptions: { globals: { beforeEach: 'readonly', jest: 'readonly' } },
  },
  {
    files: ['**/*.{cjs,js,mjs}'],
    rules: {
      'no-restricted-syntax': [
        'error',
        ...looks,
        {
          selector: 'Literal[value=/^expo\\/internal/]',
          message:
            'Expo changes its internal files without notice. Use the package that its documents name.',
        },
      ],
    },
  },
  {
    files: ['**/virtual-list.web.tsx'],
    rules: { 'react-hooks/incompatible-library': 'off' },
  },
  {
    files: ['**/older-webkit.ts'],
    rules: { 'no-extend-native': ['error', { exceptions: ['Array'] }] },
  },
  {
    files: ['packages/ui/src/components/text.tsx'],
    rules: forbid(words, code, drawnByHand, foldedByHand, ...movement),
  },
]);
