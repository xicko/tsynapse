const { createElement } = require('react');
const { act, create } = require('react-test-renderer');

const isPlain = (value) => ['string', 'number', 'boolean'].includes(typeof value);

function nameOf(type) {
  return typeof type === 'string' ? type : (type?.displayName ?? type?.name ?? 'Component');
}

function toldInShort() {
  const props = Object.entries(this.props).filter(
    ([name, value]) => name !== 'children' && isPlain(value),
  );
  return {
    $$typeof: Symbol.for('react.test.json'),
    type: nameOf(this.type),
    props: Object.fromEntries(props),
    children: this.children.filter(isPlain),
  };
}

let rendered;
act(() => {
  rendered = create(createElement('View'));
});
Object.getPrototypeOf(rendered.root).toJSON = toldInShort;
act(() => rendered.unmount());
