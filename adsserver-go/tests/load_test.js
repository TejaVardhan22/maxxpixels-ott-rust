import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 200 }, // Ramp-up to 200 VUs
    { duration: '1m', target: 1000 }, // Ramp-up to 1000 VUs (simulating high throughput)
    { duration: '30s', target: 0 },    // Ramp-down
  ],
  thresholds: {
    http_req_duration: ['p(95)<30', 'p(99)<75'], // Latency bounds (p95 < 30ms, p99 < 75ms)
  },
};

const BASE_URL = __ENV.API_URL || 'http://localhost:8080';
const TENANT_ID = 't_test_tenant_id';

export default function () {
  const url = `${BASE_URL}/v1/ad/request?tenant_id=${TENANT_ID}`;
  
  const payload = JSON.stringify({
    publisher_id: 'pub_test_123',
    property_id: 'prop_site_001',
    placement_id: 'homepage_banner',
    formats: ['banner'],
    sizes: [{ width: 300, height: 250 }],
    page: {
      url: 'https://example.com/tech-news',
      domain: 'example.com',
      category: 'technology',
      keywords: ['ai', 'cloud', 'data']
    },
    device: {
      type: 'mobile',
      os: 'android',
      browser: 'chrome',
      language: 'en'
    },
    app: {
      bundle_id: 'com.example.app',
      version: '1.0.0'
    },
    user: {
      id: 'usr_anonymous_tester',
      segments: ['tech-audiences']
    },
    context: {
      country: 'IN',
      region: 'KA'
    }
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
      'X-Tenant-ID': TENANT_ID,
    },
  };

  const res = http.post(url, payload, params);

  check(res, {
    'status is 200': (r) => r.status === 200,
    'fill is filled or no_fill': (r) => {
      const body = JSON.parse(r.body);
      return body.success && (body.data.status === 'FILLED' || body.data.status === 'NO_FILL');
    },
  });

  sleep(0.1); // Small pacing delay per virtual user loop
}
