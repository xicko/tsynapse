function skipQuoted(source, start, quote, escapes) {
  let index = start + quote.length;
  while (index < source.length) {
    if (escapes && source[index] === '\\') index += 2;
    else if (source.startsWith(quote, index)) return index + quote.length;
    else index += 1;
  }
  return source.length;
}

function skipRustRaw(source, start) {
  const opening = /^[bc]?r(#*)"/.exec(source.slice(start, start + 20));
  if (!opening) return start;
  const closing = `"${opening[1]}`;
  const end = source.indexOf(closing, start + opening[0].length);
  return end === -1 ? source.length : end + closing.length;
}

function skipLiteral(source, index, path) {
  const character = source[index];
  if (path.endsWith('.rs')) {
    const previous = source[index - 1] ?? ' ';
    if (/[bcr]/.test(character) && !/\w/.test(previous)) {
      const end = skipRustRaw(source, index);
      if (end !== index) return end;
    }
    if (character === "'") {
      const literal = /^'(\\.[^']*|[^\\'])'/u.exec(source.slice(index, index + 14));
      return literal ? index + literal[0].length : index + 1;
    }
  }
  if (/\.(kts?|swift|gradle)$/.test(path) && source.startsWith('"""', index)) {
    return skipQuoted(source, index, '"""', path.endsWith('.swift'));
  }
  if (character === '`' && path.endsWith('.go')) return skipQuoted(source, index, '`', false);
  if (character === '"') return skipQuoted(source, index, '"', true);
  if (character === "'" && !path.endsWith('.swift')) return skipQuoted(source, index, "'", true);
  return index;
}

export function scanCurly(source, path) {
  const comments = [];
  let index = 0;
  while (index < source.length) {
    if (source.startsWith('//', index)) {
      const newline = source.indexOf('\n', index);
      const end = newline === -1 ? source.length : newline;
      comments.push({ start: index, end });
      index = end;
    } else if (source.startsWith('/*', index)) {
      const closing = source.indexOf('*/', index + 2);
      const end = closing === -1 ? source.length : closing + 2;
      comments.push({ start: index, end });
      index = end;
    } else {
      const next = skipLiteral(source, index, path);
      index = next === index ? index + 1 : next;
    }
  }
  return comments;
}
