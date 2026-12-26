import { connect, createServer } from 'node:net';
import { createInterface } from 'node:readline';
import { setTimeout as wait } from 'node:timers/promises';

export const buildPort = 17431;
export const testPort = 17432;
export const mergePort = 17434;

const firstPort = 17429;
const capacityForTwo = 10;
const greeting = 'tsynapse verify ';
const patience = 10_000;
const pause = 100;
const headStart = 1000;
const longestWait = 50 * 60_000;

export function placesOf(capacity, port = firstPort) {
  return capacity >= capacityForTwo ? [port, port + 1] : [port];
}

function listen(port, holder) {
  const visitors = new Set();
  const server = createServer((visitor) => {
    visitors.add(visitor);
    visitor.on('error', () => visitor.destroy());
    visitor.once('close', () => visitors.delete(visitor));
    visitor.write(`${greeting}${JSON.stringify(holder)}\n`);
  });
  const leave = () => {
    server.close();
    for (const visitor of visitors) visitor.destroy();
  };
  return new Promise((resolve, reject) => {
    server.once('error', (error) => (error.code === 'EADDRINUSE' ? resolve() : reject(error)));
    server.listen({ port, host: '127.0.0.1', exclusive: true }, () => resolve(leave));
  });
}

function visit(port) {
  const socket = connect({ port, host: '127.0.0.1' });
  const left = new Promise((resolve) => socket.once('close', resolve));
  const holder = new Promise((resolve, reject) => {
    const refuse = () => {
      socket.destroy();
      reject(new Error(`another program uses port ${port}, which keeps the runs apart`));
    };
    const timer = setTimeout(refuse, patience);
    const lines = createInterface({ input: socket });
    lines.on('error', () => socket.destroy());
    lines.once('line', (line) => {
      if (!line.startsWith(greeting)) return refuse();
      resolve(JSON.parse(line.slice(greeting.length)));
    });
    left.then(() => {
      clearTimeout(timer);
      resolve();
    });
  });
  return { port, holder, left, end: () => socket.destroy() };
}

async function look(ports, decide) {
  const visits = ports.map(visit);
  try {
    const seen = await Promise.all(
      visits.map(async ({ port, holder, left }) => ({ port, left, holder: await holder })),
    );
    return await decide(seen.filter(({ holder }) => holder));
  } finally {
    for (const { end } of visits) end();
  }
}

const excludes = (own, port) => (other) =>
  other.holder.all ||
  (other.holder.folder === own.folder && (other.holder.works || other.port < port));

async function enter(port, ports, holder) {
  const own = { ...holder, works: false };
  const leave = await listen(port, own);
  if (!leave) return;
  const others = ports.filter((other) => other !== port);
  try {
    if (!(await look(others, (seen) => seen.some(excludes(own, port))))) {
      own.works = true;
      return leave;
    }
  } catch (error) {
    leave();
    throw error;
  }
  leave();
}

export async function takeTurn({ ports, holder, onWait, began = Date.now() }) {
  const announced = new Set();
  let refused = 0;
  const waitFor = async (seen) => {
    for (const { holder: other } of seen) {
      if (!announced.has(other.pid)) onWait(other);
      announced.add(other.pid);
    }
    await Promise.race(seen.map(({ left }) => left));
    await wait(headStart * Math.max(0, 1 - (Date.now() - began) / longestWait));
  };
  for (;;) {
    const free = await look(ports, async (seen) => {
      const own = seen.filter(excludes(holder, Infinity));
      const taken = new Set(seen.map(({ port }) => port));
      const port = ports.find((each) => !taken.has(each));
      if (own.length === 0 && port) return port;
      refused = 0;
      await waitFor(own.length > 0 ? own : seen);
    });
    if (!free) continue;
    const leave = await enter(free, ports, holder);
    if (leave) return leave;
    refused += 1;
    if (refused * pause > patience) {
      throw new Error(`port ${free}, which keeps the runs apart, cannot be used`);
    }
    await wait(pause);
  }
}

export async function takeAllTurns({ ports, holder, onWait }) {
  const began = Date.now();
  const releases = [];
  for (const port of ports) {
    const own = { ...holder, all: true };
    releases.push(await takeTurn({ ports: [port], holder: own, onWait, began }));
  }
  return () => releases.forEach((leave) => leave());
}
