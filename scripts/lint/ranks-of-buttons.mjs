const button = /^(Button|QuietButton|WideButton|AnswerButton)$/;

const nameOf = ({ openingElement }) => openingElement.name.name ?? '';

const attributeOf = ({ attributes }, name) => attributes.find((one) => one.name?.name === name);

const hasWords = ({ openingElement }) => !openingElement.selfClosing;

const isMain = (node) =>
  node.type === 'JSXElement' &&
  hasWords(node) &&
  attributeOf(node.openingElement, 'look')?.value?.value === 'primary';

const isBin = (node) =>
  (node?.type === 'Identifier' && node.name === 'Trash2') ||
  (node?.type === 'MemberExpression' &&
    node.object.name === 'pictures' &&
    node.property.name === 'delete');

const oneFilled = {
  meta: {
    type: 'problem',
    schema: [],
    messages: {
      found:
        'Only the main one of these buttons is filled. Give this one look="outline", or make it a QuietButton when it is a side action.',
    },
  },
  create: ({ report }) => {
    const check = ({ children }) => {
      const second = children.filter(isMain)[1];
      if (second) report({ node: second.openingElement, messageId: 'found' });
    };
    return { JSXElement: check, JSXFragment: check };
  },
};

const deletingLooksTheSame = {
  meta: {
    type: 'problem',
    schema: [],
    messages: {
      found:
        'What deletes looks the same everywhere, and is never quiet. Take DeleteButton of @/components/delete-button.',
    },
  },
  create: ({ report }) => ({
    JSXElement(node) {
      if (!button.test(nameOf(node)) || !hasWords(node)) return;
      const icon = attributeOf(node.openingElement, 'icon');
      if (isBin(icon?.value?.expression)) report({ node: icon, messageId: 'found' });
    },
    ObjectExpression({ properties }) {
      const named = (name) => properties.find(({ key }) => key?.name === name);
      const icon = named('icon');
      if (named('words') && isBin(icon?.value)) report({ node: icon, messageId: 'found' });
    },
  }),
};

export const ranksOfButtons = {
  'one-filled-button': oneFilled,
  'deleting-looks-the-same': deletingLooksTheSame,
};
