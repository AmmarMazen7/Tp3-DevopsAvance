import http from 'k6/http';
import { check } from 'k6';

const MODE     = __ENV.MODE || 'constant';        // constant | ramp
const RATE     = parseInt(__ENV.RATE || '50');    // requests per second (constant mode)
const DURATION = __ENV.DURATION || '3m';
const STAGE    = __ENV.STAGE || '60s';            // duration of each ramp stage
const BASE_URL = __ENV.BASE_URL || 'http://localhost:30080';

const constant = {
  executor: 'constant-arrival-rate',
  rate: RATE, timeUnit: '1s', duration: DURATION,
  preAllocatedVUs: 60, maxVUs: 1500,
};

const ramp = {
  executor: 'ramping-arrival-rate',
  startRate: 10, timeUnit: '1s',
  preAllocatedVUs: 60, maxVUs: 1500,
  stages: [
    { target: 50,  duration: STAGE },
    { target: 80,  duration: STAGE },
    { target: 110, duration: STAGE },
    { target: 150, duration: STAGE },
    { target: 150, duration: STAGE },
  ],
};

export const options = {
  scenarios: { load: MODE === 'ramp' ? ramp : constant },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export default function () {
  const payload = JSON.stringify({
    item: 'book-' + (__ITER % 50),
    qty: 1 + (__ITER % 5),
    customer_id: 'c-' + __VU,
  });
  const res = http.post(`${BASE_URL}/order`, payload, {
    headers: { 'Content-Type': 'application/json' },
    timeout: '15s',
  });
  check(res, { 'status is 200': (r) => r.status === 200 });
}