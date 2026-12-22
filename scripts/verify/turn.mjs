import { connect, createServer } from 'node:net';
import { createInterface } from 'node:readline';
import { setTimeout as wait } from 'node:timers/promises';

export const turnPort = 7429;

const greeting = 'tsynapse verify ';
const patience = 10_000;
const pause = 100;

function listen(port, holder) {
  const server = createServer((visitor) => {
    visitor.on('error', () => visitor.destroy());
    visitor.write(`${greeting}${JSON.stringify(holder)}\n`);
  });
  return new Promise((resolve, reject) => {
    server.once('error', (error) => (error.code === 'EADDRINUSE' ? resolve() : reject(error)));
    server.listen({ port, host: '127.0.0.1', exclusive: true }, () => resolve(server));
  });
}

function watchHolder(port, onHolder) {
  return new Promise((resolve, reject) => {
    const socket = connect({ port, host: '127.0.0.1' });
    const refuse = () => {
      socket.destroy();
      reject(new Error(`another program uses port ${port}, which keeps the runs apart`));
    };
    const timer = setTimeout(refuse, patience);
    let greeted = false;
    const lines = createInterface({ input: socket });
    lines.on('error', () => socket.destroy());
    lines.once('line', (line) => {
      if (!line.startsWith(greeting)) return refuse();
      clearTimeout(timer);
      greeted = true;
      onHolder(JSON.parse(line.slice(greeting.length)));
    });
    socket.once('close', () => {
      clearTimeout(timer);
      resolve(greeted);
    });
  });
}

export async function takeTurn({ port, holder, onWait }) {
  let refused = 0;
  for (;;) {
    const server = await listen(port, holder);
    if (server) return () => server.close();
    const greeted = await watchHolder(port, onWait);
    refused = greeted ? 0 : refused + 1;
    if (refused * pause > patience) {
      throw new Error(`port ${port}, which keeps the runs apart, cannot be used`);
    }
    if (!greeted) await wait(pause);
  }
}
