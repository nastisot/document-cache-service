import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const BASE_URL = __ENV.BASE_URL || 'http://host.docker.internal:8081';
const ADMIN_TOKEN = __ENV.ADMIN_TOKEN;

const readErrors = new Rate('read_errors');

export const options = {
    stages: [
        { duration: '10s', target: 10 },
        { duration: '20s', target: 10 },
        { duration: '10s', target: 50 },
        { duration: '20s', target: 50 },
        { duration: '10s', target: 100 },
        { duration: '30s', target: 100 },
        { duration: '10s', target: 0 },
    ],

    thresholds: {
        read_errors: ['rate<0.01'],
        'http_req_duration{operation:list}': ['p(95)<200'],
        'http_req_duration{operation:get}': ['p(95)<200'],
        'http_req_duration{operation:head}': ['p(95)<200'],
    },

    summaryTrendStats: [
        'avg', 'min', 'med', 'max', 'p(95)', 'p(99)',
    ],

    systemTags: [
        'status', 'method', 'name',
        'scenario', 'expected_response',
    ],
};

function requireOK(response, operation) {
    if (response.status !== 200) {
        throw new Error(
            `${operation} failed: HTTP ${response.status}`
        );
    }
}

export function setup() {
    if (!ADMIN_TOKEN) {
        throw new Error('ADMIN_TOKEN is required');
    }

    const login = `loaduser${Date.now()}`;
    const password = 'Strong123!';

    const register = http.post(
        `${BASE_URL}/api/register`,
        JSON.stringify({
            token: ADMIN_TOKEN,
            login: login,
            pswd: password,
        }),
        {
            headers: {
                'Content-Type': 'application/json',
            },
            tags: { name: 'register' },
        }
    );

    requireOK(register, 'register');

    const auth = http.post(
        `${BASE_URL}/api/auth`,
        {
            login: login,
            pswd: password,
        },
        {
            tags: { name: 'auth' },
        }
    );

    requireOK(auth, 'auth');

    const token = auth.json('response.token');

    if (!token) {
        throw new Error('Empty authentication token');
    }

    const content = 'a'.repeat(64 * 1024);

    for (let i = 0; i < 50; i++) {
        const name = `document-${i}.txt`;

        const response = http.post(
            `${BASE_URL}/api/docs`,
            {
                meta: JSON.stringify({
                    name: name,
                    file: true,
                    public: false,
                    token: token,
                    mime: 'text/plain',
                    grant: [],
                }),

                file: http.file(content, name, 'text/plain'),
            },
            {
                tags: { name: 'upload' },
            }
        );

        requireOK(response, 'upload');
    }

    const list = http.get(
        `${BASE_URL}/api/docs?token=${encodeURIComponent(token)}`,
        {
            tags: { name: 'setup_list' },
        }
    );

    requireOK(list, 'list');

    const docs = list.json('data.docs');

    if (!docs || docs.length !== 50) {
        throw new Error('Expected 50 documents');
    }

    return {
        token: token,
        ids: docs.map(doc => doc.id),
        fileSize: content.length,
    };
}

export default function (data) {
    const token = encodeURIComponent(data.token);

    const id = data.ids[
        Math.floor(Math.random() * data.ids.length)
        ];

    const random = Math.random();

    let response;
    let success;

    if (random < 0.5) {
        response = http.get(
            `${BASE_URL}/api/docs?token=${token}`,
            {
                tags: {
                    name: 'GET /api/docs',
                    operation: 'list',
                },
            }
        );

        success = check(response, {
            'list status is 200': r => r.status === 200,
            'list contains 50 documents': r =>
                r.status === 200 &&
                r.json('data.docs').length === 50,
        });

    } else if (random < 0.9) {
        response = http.get(
            `${BASE_URL}/api/docs/${id}?token=${token}`,
            {
                tags: {
                    name: 'GET /api/docs/:id',
                    operation: 'get',
                },
            }
        );

        success = check(response, {
            'get status is 200': r => r.status === 200,
            'file size is correct': r =>
                r.body.length === data.fileSize,
        });

    } else {
        response = http.head(
            `${BASE_URL}/api/docs/${id}?token=${token}`,
            {
                tags: {
                    name: 'HEAD /api/docs/:id',
                    operation: 'head',
                },
            }
        );

        success = check(response, {
            'head status is 200': r => r.status === 200,
            'head has no body': r =>
                !r.body || r.body.length === 0,
        });
    }

    readErrors.add(!success);

    sleep(0.1);
}

export function teardown(data) {
    const token = encodeURIComponent(data.token);

    for (const id of data.ids) {
        const response = http.del(
            `${BASE_URL}/api/docs/${id}?token=${token}`,
            null,
            {
                tags: { name: 'cleanup_document' },
            }
        );

        requireOK(response, 'delete');
    }

    const logout = http.del(
        `${BASE_URL}/api/auth/${token}`,
        null,
        {
            tags: { name: 'logout' },
        }
    );

    requireOK(logout, 'logout');
}