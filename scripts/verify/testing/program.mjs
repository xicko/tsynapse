import { main } from '../cli.mjs';

const { folder, stages, ports, buildPort } = JSON.parse(process.env.VERIFY_FIXTURE);
await main({ folder, ports, buildPort, plan: () => stages });
