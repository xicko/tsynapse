const heartbeat = 20_000;

const eventOf = (type) =>
  JSON.stringify({ id: crypto.randomUUID(), type, at: new Date().toISOString() });

export async function meetsTheHub(page) {
  await page.routeWebSocket(/\/api\/v1\/agent-sessions\/[^/]+\/live$/, (socket) => {
    socket.send(JSON.stringify({ type: 'snapshot', blocks: [], ended: [] }));
  });
  await page.routeWebSocket(/\/api\/v1\/events(\?|$)/, (socket) => {
    socket.send(eventOf('ready'));
    const beat = setInterval(() => socket.send(eventOf('heartbeat')), heartbeat);
    socket.onClose(() => clearInterval(beat));
    page.once('close', () => clearInterval(beat));
  });
}
