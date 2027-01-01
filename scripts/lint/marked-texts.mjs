import lingui from 'eslint-plugin-lingui';

const products = [
  'Android|Anthropic|App Store|Bark|Claude Code|Codex|English|Homebrew|Linux|Microsoft Store',
  'OpenAI|Tailscale|Windows|iOS|macOS',
].join('|');

const usual = {
  useTsTypes: true,
  ignore: [
    '^(?![A-Z])\\S+$',
    '^[A-Z0-9_-]+$',
    `^(${products})$`,
    '^(Alt|Ctrl)\\+|^Arrow(Down|Left|Right|Up)$',
    '^(a|button|input|textarea)(\\[|, )|^\\[[\\w-]+=',
    '^M[\\d. ]*[HV][\\dHV. -]*$|^M[\\d. -]+\\d[\\dHMVZ. -]*$|^rotate\\(',
    '^[a-z]+-(src|action|uri) |^Content-Security-Policy$',
    '\\bmonospace$|^Menlo$',
    '^T[\\d:]+Z?$',
    '^use dom$',
    '^\\w+Error$|^Inter_',
    '^@font-face|^U\\+\\d',
  ],
  ignoreNames: [
    { regex: { pattern: '^[A-Z0-9_-]+$' } },
    'aria-keyshortcuts',
    'backgroundImage',
    'caption',
    'command',
    'errand',
    'id',
    'ids',
    'key',
    'rel',
    'src',
    'testID',
    'transition',
    'transitionProperty',
    'type',
    'unasked',
    'ways',
  ],
  ignoreFunctions: [
    '*.addEventListener',
    '*.endsWith',
    '*.includes',
    '*.indexOf',
    '*.matchMedia',
    '*.openFromPanel',
    '*.querySelector',
    '*.setRequestHeader',
    '*.startsWith',
    '*headers.get',
    '*headers.has',
    '*headers.set',
    'DOMException',
    'Date',
    'Directory',
    'Reflect.*',
    'RegExp',
    'matchMedia',
    'oneOff',
    'requireNative*',
    'timeFormat',
    'withoutPicture',
  ],
  ignoreMethodsOnTypes: ['Map.get', 'Map.has', 'Set.has'],
};

const app = 'apps/mobile/src/';
const agents = `${app}features/agents/`;
const files = `${app}features/files/`;

const holdNoTexts = [
  `${agents}{pages/reply,start/pull-task,text/markdown/languages}.ts`,
  `${app}features/camera/view/{painter.ts,picture-view.tsx}`,
  `${app}features/mock-location/{map-credits,map/map-view}.tsx`,
  `${app}features/nodes/add-computer.ts`,
  `${app}features/panel/panel-keys.ts`,
  `${app}keyboard/{free-keys,global-keys,use-shortcut.web,which-key}.ts`,
  `${app}palette/words-of-settings.ts`,
  `${files}file-kind.ts`,
  'packages/ui/src/scrollbar/look.ts',
  'packages/ui/src/theme/{font,in-css,palette,themes}.ts',
];
const haveErrorsNobodyReads = [
  `${app}features/{clipboard/as-png.web,remote/secret,settings/licenses/own-list.web,share/content-of.web}.ts`,
  `${app}hub/hub-session.tsx`,
  `${app}features/terminals/emulator/pasted.ts`,
  `${files}on-device/{downloads,shell-files.web,sources.android,thumbnail.web}.ts`,
  `${files}transfers/{native-engine,send-chunks}.ts`,
  `${files}view/document/{decoders,use-parts}.ts`,
  'packages/ui/src/sheets/shown-sheets.ts',
];
const joinWordsForPrograms = [
  `${agents}{changes/comment-text.ts,organize/session-name-sheet.tsx}`,
  `${app}features/devices/power/turn-on.ts`,
];
const palette = `${app}palette/`;

const inOneFile = {
  [`${agents}accounts/limit-words.ts`]: {
    ignore: ['^5 hours$', '^(Free|Go|Plus|Pro|Team|Business|Enterprise|Edu)$'],
  },
  [`${agents}approvals/permission-request.tsx`]: { ignoreNames: ['splitRequest'] },
  [`${agents}approvals/plan-request.tsx`]: { ignoreNames: ['shorterPlan'] },
  [`${agents}attachments/on-device/copies.ts`]: { ignore: ['^Image(Picker|Manipulator)$'] },
  [`${agents}attachments/on-device/pick.ts`]: { ignore: ['^Photo .*jpg$'] },
  [`${agents}keys.ts`]: { ignore: ['^take back$'] },
  [`${agents}opinions/hand-on-button.tsx`]: { ignore: ['^Another agent reviewed your '] },
  [`${agents}organize/session-name-sheet.tsx`]: { ignore: ['^Your question$'] },
  [`${agents}sessions/session-queries.ts`]: { ignore: ['^Nobody (answered|read) your '] },
  [`${agents}sessions/{steps/step-actions,timeline-rows}.ts`]: {
    ignore: ['^WebSearch$|^web search$'],
  },
  [`${agents}text/answer/inline-text.tsx`]: { ignore: ['^underline line-through$'] },
  [`${agents}voice/live-words.tsx`]: { ignoreNames: ['threeLines'] },
  [`${app}features/connect/code-picture.tsx`]: { ignore: ['^M h?v?h?-?z?'] },
  [`${app}features/devices/programs/set-up/use-install.ts`]: { ignore: ['^/bin/bash '] },
  [`${files}bundles.ts`]: { ignoreNames: ['others'] },
  [`${files}on-device/kept-copies.ts`]: { ignore: ['^DocumentPicker$'] },
  [`${files}on-device/dropped-files.ts`]: { ignore: ['^Thumbs\\.db$'] },
  [`${files}on-device/pasted-files.ts`]: { ignore: ['^Screenshot '] },
  [`${files}on-device/types.ts`]: { ignore: ['^(The file cannot|This device has no room)'] },
  [`${files}transfers/problems.ts`]: {
    ignore: ['^The (file has to be chosen|download does not match|hub sent less)'],
  },
  [`${files}transfers/straight-to-computer.ts`]: { ignore: ['^Something else answers at '] },
  [`${app}features/folders/folder-draft.ts`]: { ignoreNames: ['usualName'] },
  [`${app}features/jobs/command-fields.tsx`]: { ignore: ['^docker '] },
  [`${app}features/panel/now-part.tsx`]: { ignoreFunctions: ['open'] },
  [`${app}features/remote/command-field.tsx`]: { ignore: ['^adb shell '] },
  [`${app}features/remote/command-kinds.ts`]: { ignoreNames: ['text'] },
  [`${app}features/remote/screen/player/source-player.ts`]: { ignore: ['^video/mp4;'] },
  [`${app}features/terminals/key-bar/key-bar.tsx`]: {
    ignore: ['^(Home|End|Escape|Tab|Control|Alt|Shift Tab)$'],
  },
  [`${app}features/terminals/terminal-options-sheet.tsx`]: { ignore: ['^tmux ·'] },
  [`${app}hub/hub-fetch.ts`]: { ignoreFunctions: ['end'] },
  [`${app}keyboard/shortcuts-sheet.tsx`]: { ignoreNames: ['holding'] },
  [`${app}navigation/use-window-title.web.ts`]: { ignore: ['· tsynapse$'] },
  [`${palette}*-entries.ts`]: { ignore: ['^devices computers$'], ignoreNames: ['words'] },
  [`${palette}errands.tsx`]: { ignore: ['^files to send$|^page '] },
  [`${agents}changes/comment-text.ts`]: {
    ignore: ['^Comments on the changes:$|^line\\b|^in turn\\b'],
  },
  [`${agents}publish/publish-text.ts`]: {
    ignore: ['^Also:$|^(Commit|End with|Follow|Leave|Never push|When (a check,|this branch)) '],
  },
  [`${app}features/devices/power/turn-on.ts`]: { ignore: ['^& "\\$env:|^install --'] },
  [`${app}features/page-view/locked-file.ts`]: { ignore: ['^<!doctype html>'] },
  [`${app}features/pages/use-page-entries.ts`]: { ignore: ['^open elsewhere$'] },
  [`${app}features/{remote/screen/player/player-view,terminals/emulator/emulator-view}.tsx`]: {
    ignore: ['\\.tsyn-'],
  },
  [`${app}features/terminals/emulator/guarded-field.ts`]: {
    ignore: ['^(Dead|Process|Unidentified)$'],
  },
  [`${app}features/remote/screen/screen-connection.ts`]: { ignore: ['^LostScreen$'] },
  [`${app}features/terminals/emulator/limit-marks.ts`]: { ignoreNames: ['version'] },
  'packages/ui/src/show/keys.tsx': {
    ignore: ['^(Backspace|Command|Control|Enter|Escape|Option|Shift)$'],
  },
  'packages/ui/src/dates/parts/calendar-frame.tsx': { ignoreNames: ['at'] },
  'packages/ui/src/motion/rolling-rows.tsx': { ignore: ['^other line$'] },
};

const withMore = ({ ignore = [], ignoreNames = [], ignoreFunctions = [] }) => ({
  ...usual,
  ignore: [...usual.ignore, ...ignore],
  ignoreNames: [...usual.ignoreNames, ...ignoreNames],
  ignoreFunctions: [...usual.ignoreFunctions, ...ignoreFunctions],
});

const names = '/^(id|key|testID)$/';
const besideValues = [
  "TemplateLiteral[quasis.0.value.raw='']",
  ':not(TaggedTemplateExpression > *)',
  ":not(CallExpression[callee.name='plural'] *)",
  `:not(Property[key.name=${names}] *, JSXAttribute[name.name=${names}] *)`,
  ' > TemplateElement[value.raw=/^,? [a-z]{2,}/]',
].join('');

const wordsAlone = {
  meta: {
    type: 'problem',
    schema: [],
    messages: {
      unmarked: 'People read this word. Mark the whole sentence with t of @lingui/core/macro.',
    },
  },
  create: (context) => {
    const report = (node) => context.report({ node, messageId: 'unmarked' });
    return {
      [besideValues]: report,
      "CallExpression[callee.name='useTellMissing'] > Literal": report,
    };
  },
};

const rule = 'lingui/no-unlocalized-strings';
const alone = 'texts/words-alone';

export const markedTexts = [
  {
    plugins: { lingui, texts: { rules: { 'words-alone': wordsAlone } } },
    rules: { [rule]: ['error', usual], [alone]: 'error' },
  },
  ...Object.entries(inOneFile).map(([file, more]) => ({
    files: [file],
    rules: { [rule]: ['error', withMore(more)] },
  })),
  {
    files: haveErrorsNobodyReads,
    rules: { [rule]: ['error', withMore({ ignoreFunctions: ['Error'] })] },
  },
  { files: holdNoTexts, rules: { [rule]: 'off' } },
  { files: joinWordsForPrograms, rules: { [alone]: 'off' } },
];
