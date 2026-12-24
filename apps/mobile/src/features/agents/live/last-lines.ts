function lastWrite(line: string): string {
  const written = line.endsWith('\r') ? line.slice(0, -1) : line;
  return written.slice(written.lastIndexOf('\r') + 1);
}

export function lastLines(text: string, count: number): string {
  const ended = text.endsWith('\n') ? text.slice(0, -1) : text;
  return ended.split('\n').slice(-count).map(lastWrite).join('\n');
}
