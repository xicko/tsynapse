import { sentencesInParts } from './sentences-in-parts.mjs';

const textsWith = (words, message, within = '') =>
  [
    `${within}Literal[value=/${words}/]`,
    `${within}TemplateElement[value.raw=/${words}/]`,
    `${within}JSXText[value=/${words}/]`,
  ].map((selector) => ({ selector, message }));

const names = [
  'Allow|Android|Anthropic|Bark|Cargo|Claude|Code|Codex|Debian|December|Desktop|Disturb|Do|English|Enter|February|Files|Go',
  'Git|Google|Gradle|Homebrew|Linux|Mac|Markdown|Mongolian|Not|Play|Remote|Startup|Stop|Store|Tab|Tailscale|Ubuntu|Wake|Wi|Wireless',
].join('|');

const lookedAt = '(checked|tested|translated|proofread)';

export const aboutOurWork = [
  `\\b${lookedAt}\\b.*\\byet\\b`,
  `\\byet\\b.*\\b${lookedAt}\\b`,
  '\\b([Nn]obody|[Nn]o one) has (checked|tested|translated|proofread|read|reviewed|tried)\\b',
  '\\b([Uu]ntested|[Uu]ntranslated|[Ff]or now|[Tt]est build|[Tt]his build|[Nn]ot possible yet)\\b',
  '\\b[Tt]his app (can|does|has|is)\\b[^.]* yet\\b',
].join('|');

export const words = [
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
  ...textsWith(
    aboutOurWork,
    'A text is about the user, never about our own work. Say what they have or what they can do, such as "Update the hub for this", or leave it out.',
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
