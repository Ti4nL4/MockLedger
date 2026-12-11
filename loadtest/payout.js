import http from 'k6/http';
import { check } from 'k6';

export const options = {
  vus: 10,
  duration: '30s',
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  // TODO(M3): exercise payout creation with Idempotency-Key once the API exists.
  const res = http.get(`${BASE_URL}/healthz`);
  check(res, { 'status is 200': (r) => r.status === 200 });
}
