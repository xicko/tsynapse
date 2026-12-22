import { main } from '../cli.mjs';

const { folder, stages, port } = JSON.parse(process.env.VERIFY_FIXTURE);
await main({ folder, port, plan: () => stages });
