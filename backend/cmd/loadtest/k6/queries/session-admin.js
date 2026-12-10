import { graphqlRequest, checkGraphQLResponse, parseResponse } from '../lib/graphql.js';

const LOCK = `mutation LockQuizSession($id: ID!) { lockQuizSession(id: $id) { id state } }`;
const FINISH = `mutation FinishQuizSession($id: ID!) { finishQuizSession(id: $id) { id state } }`;

/** Locks or finishes a session as its admin; { ok, state, ms }. */
export function lockAndFinish(baseUrl, token, sessionId, action, timeout) {
    const name = action === 'lock' ? 'LockQuizSession' : 'FinishQuizSession';
    const started = Date.now();
    const response = graphqlRequest(baseUrl, action === 'lock' ? LOCK : FINISH, { id: sessionId }, token, name,
        { tags: { name, kind: 'admin' }, timeout: timeout || '10m' });
    const ok = checkGraphQLResponse(response, name);
    const data = parseResponse(response);
    const session = data && data[action === 'lock' ? 'lockQuizSession' : 'finishQuizSession'];
    return { ok: ok && Boolean(session), state: session ? session.state : null, ms: Date.now() - started };
}
