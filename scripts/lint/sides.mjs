import { keyOf } from './values.mjs';

const shortNames = { ml: 'marginLeft', mr: 'marginRight', pl: 'paddingLeft', pr: 'paddingRight' };
const edges = { start: 'insetInlineStart', end: 'insetInlineEnd' };
const withASide = /^(margin|padding|border)(Left|Right|Start|End)(Width|Color|Style)?$/;

function inlineName(name) {
  const found = withASide.exec(shortNames[name] ?? name);
  if (!found) return undefined;
  const [, part, side, of = ''] = found;
  return `${part}Inline${side === 'Left' || side === 'Start' ? 'Start' : 'End'}${of}`;
}

const saysStart = (name) => /(Start|End)(Width|Color|Style)?$/.test(name);
const isPlaced = ({ attributes }) => attributes.some(({ name }) => name?.name === 'position');
const isAskedOfAHook = ({ parent }) =>
  parent.type === 'CallExpression' && /^use[A-Z]/.test(parent.callee.name ?? '');

const unlike = (name) =>
  /^border/.test(name) ? `${name} together with borderStyle: 'solid'` : name;

function sides({ says, message }) {
  const create = (context) => {
    const report = (node, name, better) =>
      context.report({ node, messageId: 'side', data: { name, better: unlike(better) } });
    return {
      JSXAttribute({ name: node, parent }) {
        const { name } = node;
        const better = inlineName(name);
        if (better && says(name)) report(node, name, better);
        if (says('Start') && edges[name] && isPlaced(parent)) report(node, name, edges[name]);
      },
      'ObjectExpression > Property'(property) {
        const name = keyOf(property);
        const better = typeof name === 'string' ? inlineName(name) : undefined;
        if (better && says(name) && !isAskedOfAHook(property.parent)) {
          report(property.key, name, better);
        }
      },
    };
  };
  return { meta: { type: 'problem', schema: [], messages: { side: message } }, create };
}

export const sidesForBrowsers = {
  'side-names': sides({
    says: saysStart,
    message: '{{name}} does nothing in a browser. Use {{better}}, which counts everywhere.',
  }),
};

export const sidesOfSharedParts = {
  'left-or-right': sides({
    says: (name) => !saysStart(name),
    message: '{{name}} stays where it is on a page from right to left. Use {{better}}.',
  }),
};
