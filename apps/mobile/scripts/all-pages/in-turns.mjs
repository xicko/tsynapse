export async function inTurns(tasks, atOnce) {
  const left = [...tasks];
  const found = [];
  const work = async () => {
    for (let task = left.shift(); task; task = left.shift()) found.push(...(await task()));
  };
  await Promise.all(Array.from({ length: atOnce }, work));
  return found;
}
