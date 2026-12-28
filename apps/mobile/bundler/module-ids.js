const { createHash } = require('node:crypto');
const { dirname, relative, sep } = require('node:path');

const mostGroups = 10_000;
const mostInAGroup = 1_000;
const packageOf = /^.*node_modules\/(?:@[^/]+\/)?[^/]+/;

const groupOf = (path) => packageOf.exec(path)?.[0] ?? dirname(path);
const placeOf = (group) => createHash('sha256').update(group).digest().readUInt32BE() % mostGroups;

function lastingIds(root) {
  const ids = new Map();
  const groups = new Map();
  const taken = new Set();

  const groupFor = (path) => {
    const name = groupOf(path);
    const known = groups.get(name);
    if (known) return known;
    let place = placeOf(name);
    while (taken.has(place)) place = (place + 1) % mostGroups;
    taken.add(place);
    const group = { name, first: place * mostInAGroup, size: 0 };
    groups.set(name, group);
    return group;
  };

  return (path) => {
    const known = ids.get(path);
    if (known !== undefined) return known;
    const group = groupFor(relative(root, path).split(sep).join('/'));
    if (group.size === mostInAGroup) throw new Error(`${group.name} has too many modules`);
    const id = group.first + group.size;
    group.size += 1;
    ids.set(path, id);
    return id;
  };
}

module.exports = { lastingIds };
