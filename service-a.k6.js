import grpc from 'k6/net/grpc';
import { check, sleep } from 'k6';

const client = new grpc.Client();
// Proto is loaded relative to the current working directory.
// Run from the Service-A/ directory: `k6 run service-a.k6.js`
client.load(['./proto'], 'sum.proto');

const GRPC_ADDR = __ENV.GRPC_ADDR || 'localhost:50051';

export const options = {
  scenarios: {
    smoke: {
      executor: 'constant-vus',
      vus: Number(__ENV.VUS || 1),
      duration: __ENV.DURATION || '30s',
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    grpc_req_duration: ['p(95)<500'],
  },
};

let connected = false;

export default function () {
  if (!connected) {
    client.connect(GRPC_ADDR, { plaintext: true, reflect: false });
    connected = true;
  }

  const a = Math.floor(Math.random() * 100);
  const b = Math.floor(Math.random() * 100);
  const response = client.invoke('sum.Calculator/Add', { a, b });

  check(response, {
    'gRPC status is OK': (r) => r && r.status === grpc.StatusOK,
    'result is correct': (r) => {
      const result = r && r.message && r.message.result;
      // k6 may decode int64 as string or number depending on runtime/proto settings.
      return Number(result) === a + b;
    },
  });

  sleep(Number(__ENV.SLEEP || 1));
}
