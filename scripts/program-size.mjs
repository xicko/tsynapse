const mayGrow = 2;
const megabyte = 1_000_000;

export function growthOf(platform, bytes, known) {
  const size = bytes / megabyte;
  const before = known[platform];
  if (before === undefined) return `tsyn for ${platform} has no size there yet`;
  if (size - before <= mayGrow) return undefined;
  return `tsyn for ${platform} was ${before.toFixed(1)} MB and is ${size.toFixed(1)} MB now`;
}
