import {
  isDrawnWithTokens,
  isInStyle,
  keyOf,
  nameOfCall,
  takesTokens,
  usesTokens,
  valuesOf,
} from './values.mjs';

const onAScale = {
  space: {
    of: /^(gap|rowGap|columnGap|[pm][xytblr]?|[tblr]|top|bottom|left|right|inset(Inline(Start|End))?|(padding|margin)(Top|Bottom|Left|Right|Horizontal|Vertical|(Inline)?(Start|End))?)$/,
    scales: ['space'],
  },
  size: {
    of: /^(width|height|flexBasis|minW|minH|maxW|maxH|(min|max)(Width|Height)|tallest)$/,
    scales: ['size', 'width'],
  },
  icon: { of: /^(size|iconSize)$/, scales: ['icon'] },
  corner: {
    of: /^(rounded|border((Top|Bottom)?(Left|Right)?|(Start|End)(Start|End))Radius)$/,
    scales: ['radius'],
  },
  'font-size': { of: /^fontSize$/, scales: ['fontSize'] },
  'line-height': { of: /^lineHeight$/, scales: ['lineHeight'] },
  line: {
    of: /^(border(Top|Bottom|Left|Right|Inline(Start|End))?Width|strokeWidth)$/,
    scales: ['line'],
  },
  layer: { of: /^(z|zIndex)$/, scales: ['zIndex'] },
};

const byMeaning = {
  opacity: {
    of: /^opacity$/,
    isBare: (value) => typeof value === 'number' && value !== 0 && value !== 1,
    message:
      "Say what the opacity {{value}} means: {{names}}. If it is none of these, write oneOff({{value}}, 'why it has to be this').",
  },
  'focus-ring': {
    of: /^outline(Width|Offset)$/,
    isBare: (value) => typeof value === 'number' && value !== 0,
    message: 'Use focusRing or focusRingOutside instead of writing "{{name}}" by hand.',
  },
  shadow: {
    of: /^(boxShadow|elevation|shadow(Radius|Opacity))$/,
    isBare: (value) => value !== 0 && value !== 'none',
    message: 'Use a shadow with a name: {{names}}.',
  },
  color: {
    of: /^(color|bg|background|(background|border|outline|shadow|text|placeholderText|tint)Color|fill|stroke)$/,
    isBare: (value) =>
      typeof value === 'string' && !/^(\$.*|transparent|none|inherit|currentColor)$/.test(value),
    message:
      "{{value}} is a raw colour. Use a name of the theme, such as $textMuted, which fits light and dark. If it has to be this one, write oneOff('{{value}}', 'why it has to be this').",
  },
};

const alsoOutsideOfStyles =
  /^(width|height|size|color|fill|stroke|top|bottom|left|right|[pmtblrz])$/;
const everyKind = [...Object.values(onAScale), ...Object.values(byMeaning)];
const scalesWithNames = new Set(['width', 'icon', 'line']);
const rawColor =
  /^#([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$|\b(rgb|hsl|hwb|lab|lch|oklab|oklch)a?\(/i;
const fontOfCode = /\b(Menlo|Consolas|Courier|monospace)\b/;
const fewestWords = 3;

const saysStyle = (name) =>
  typeof name === 'string' &&
  !alsoOutsideOfStyles.test(name) &&
  everyKind.some(({ of }) => of.test(name));

function isStyle(property) {
  const { parent } = property;
  return parent.properties.map(keyOf).some(saysStyle) || usesTokens(parent) || isInStyle(property);
}

function onEachValue(of, { sourceCode }, tell) {
  const check = (name, value, inTokens) => {
    for (const found of valuesOf(value, sourceCode)) tell({ ...found, name, inTokens });
  };
  return {
    JSXAttribute({ name, value, parent }) {
      if (typeof name.name !== 'string' || !of.test(name.name)) return;
      const given = value?.type === 'JSXExpressionContainer' ? value.expression : value;
      check(name.name, given, isDrawnWithTokens(parent, sourceCode));
    },
    'ObjectExpression > Property'(property) {
      const name = keyOf(property);
      if (typeof name !== 'string' || !of.test(name) || !isStyle(property)) return;
      check(name, property.value, takesTokens(property, sourceCode));
    },
  };
}

const problem = (messages, create, more = {}) => ({
  meta: { type: 'problem', schema: [], messages, ...more },
  create,
});

const asToken = ({ part, step }) => (scalesWithNames.has(part) ? `$${part}.${step}` : `$${step}`);

function inCode({ part, step }) {
  if (/^[a-z]/i.test(step)) return `scale.${part}.${step}`;
  return /^\d+$/.test(step) ? `scale.${part}[${step}]` : `scale.${part}['${step}']`;
}

function nearestTo(value, steps, write) {
  return steps
    .filter(
      (step, index) =>
        step.value !== 0 && steps.findIndex((one) => one.value === step.value) === index,
    )
    .toSorted((one, other) => Math.abs(one.value - value) - Math.abs(other.value - value))
    .slice(0, 2)
    .map((step) => `${write(step)} (${step.value})`)
    .join(' and ');
}

function takeFromScale({ of, scales }, scale) {
  const steps = scales.flatMap((part) =>
    Object.entries(scale[part]).map(([step, value]) => ({ part, step, value })),
  );
  const messages = {
    known: '{{value}} has a name for "{{name}}": {{token}}.',
    unknown:
      '{{value}} is no step of the scale for "{{name}}". The nearest are {{near}}. If it has to be {{value}}, write oneOff({{value}}, \'why it has to be this\').',
  };
  const create = (context) =>
    onEachValue(of, context, ({ at, value, direct, inSum, name, inTokens }) => {
      if (typeof value !== 'number' || value === 0) return;
      const write = inTokens && !inSum ? asToken : inCode;
      const step = steps.find((one) => one.value === value);
      if (!step) {
        const near = nearestTo(value, steps, write);
        context.report({ node: at, messageId: 'unknown', data: { value, name, near } });
        return;
      }
      const token = write(step);
      const inBraces = at.parent.type === 'JSXExpressionContainer';
      const fix = (fixer) =>
        fixer.replaceText(inBraces ? at.parent : at, inBraces ? `"${token}"` : `'${token}'`);
      const data = { value, name, token };
      context.report({ node: at, messageId: 'known', data, fix: inTokens && direct ? fix : null });
    });
  return problem(messages, create, { fixable: 'code' });
}

function sayTheMeaning({ of, isBare, message }, names = []) {
  return problem({ bare: message }, (context) =>
    onEachValue(of, context, ({ at, value, name }) => {
      const data = { value, name, names: names.join(', ') };
      if (isBare(value)) context.report({ node: at, messageId: 'bare', data });
    }),
  );
}

function neverRaw(rule) {
  const create = (context) => {
    const told = new Set();
    const report = (found) => {
      told.add(found.node);
      context.report(found);
    };
    const { sourceCode } = context;
    return {
      ...rule.create({ sourceCode, report }),
      Literal(node) {
        const { value, parent } = node;
        if (typeof value !== 'string' || !rawColor.test(value) || told.has(node)) return;
        const named = parent.type === 'JSXAttribute' ? parent.name.name : keyOf(parent);
        const isOneOff = parent.type === 'CallExpression' && nameOfCall(parent) === 'oneOff';
        if (isOneOff || byMeaning.shadow.of.test(named ?? '')) return;
        context.report({ node, messageId: 'bare', data: { value } });
      },
    };
  };
  return { ...rule, create };
}

const oneFontOfCode = problem(
  {
    font: 'Use codeStyle or codeFont of @tsynapse/ui, in a web view codeFont of @tsynapse/ui/plain.',
  },
  (context) => ({
    Literal(node) {
      if (fontOfCode.test(node.value)) context.report({ node, messageId: 'font' });
    },
  }),
);

const reasonsAt = { oneOff: 1, withoutPicture: 0 };

const withAReason = problem(
  { reason: 'Say in a few words why {{name}} is needed here.' },
  (context) => ({
    'CallExpression[callee.name=/^(oneOff|withoutPicture)$/]'(node) {
      const { name } = node.callee;
      const reason = node.arguments[reasonsAt[name]];
      const words = typeof reason?.value === 'string' ? reason.value.trim().split(/\s+/) : [];
      if (words.length < fewestWords) context.report({ node, messageId: 'reason', data: { name } });
    },
  }),
);

const mapped = (kinds, make) =>
  Object.fromEntries(Object.entries(kinds).map(([name, kind]) => [name, make(kind, name)]));

export function noBareValues({ scale, faded, shadow }) {
  const names = {
    opacity: Object.entries(faded).map(([name, value]) => `faded.${name} (${value})`),
    shadow: Object.keys(shadow).map((name) => `shadow.${name}`),
  };
  const meanings = mapped(byMeaning, (kind, name) => sayTheMeaning(kind, names[name]));
  return {
    ...mapped(onAScale, (kind) => takeFromScale(kind, scale)),
    ...meanings,
    color: neverRaw(meanings.color),
    'code-font': oneFontOfCode,
    'one-off': withAReason,
  };
}
