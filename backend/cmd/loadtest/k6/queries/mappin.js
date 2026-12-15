import http from 'k6/http';
import { graphqlRequest, checkGraphQLResponse, parseResponse } from '../lib/graphql.js';

// MAP_PIN ("find the position in the temple") operations for
// k6/mappin-rampspike.js and k6/mappin-multisession.js.
//
// The app has no MAP_PIN UI yet, so the page query below is an assumption: the
// challenge page (queries/challenge.js, frontend challenge.gql) plus the
// MapPinQuestion and MapPinResponse fields a map-pin UI needs, including every
// gated field (correctPosition, correctArea, pointsEarned, distance), so the
// reveal checks run on every load.

const MAP_PIN_QUESTION_FIELDS = `
            ... on MapPinQuestion {
              description
              points
              scoringMode
              mapWidth
              mapHeight
              fullPointsRadius
              zeroPointsRadius
              correctPosition { x y }
              correctArea { x y }
              image { url width height blurhash }
            }`;

const MAPPIN_PAGE_QUERY = `
query ChallengePage($challengeId: ID!) {
  myCurrentProject {
    myPoints
  }
  challenge(id: $challengeId) {
    __typename
    id
    name
    description
    userEnrolledAt
    userCompletedAt
    ... on QuizChallenge {
      quiz {
        id
        name
        timeoutSeconds
        revealCorrectAnswers
        allowRetakes
        completionPoints
        userCanStart
        userActiveSubmission {
          id
        }
        userActiveSession {
          id
          state
        }
        userSubmissions {
          id
          startedAt
          completedAt
          expiresAt
          score
          maxScore
          pointsAwarded
          orderedQuestions {
            __typename
            id
            questionText
            questionOrder
            timeoutSeconds
            ... on PredefinedQuestion {
              allowMultipleSelection
              predefinedAnswers {
                id
                answerText
                answerOrder
                isCorrect
              }
            }${MAP_PIN_QUESTION_FIELDS}
          }
          responses {
            __typename
            id
            answeredAt
            timeSpentSeconds
            pointsEarned
            question {
              id
            }
            ... on PredefinedResponse {
              isCorrect
              selectedAnswers {
                id
                isCorrect
              }
            }
            ... on MapPinResponse {
              submittedPosition { x y }
              distance
              isCorrect
            }
          }
        }
      }
    }
  }
}
`;

const START_MAPPIN_SESSION_MUTATION = `
mutation StartQuizSession($sessionId: ID!) {
  startQuizSession(sessionId: $sessionId) {
    id
    completedAt
    orderedQuestions {
      __typename
      id
      questionOrder
      ... on PredefinedQuestion {
        predefinedAnswers {
          id
          answerOrder
        }
      }${MAP_PIN_QUESTION_FIELDS}
    }
  }
}
`;

const RESPONSE_FIELDS = `
    id
    answeredAt
    pointsEarned
    ... on MapPinResponse {
      submittedPosition { x y }
      distance
    }
    ... on PredefinedResponse {
      isCorrect
    }`;

const SUBMIT_ANSWER_MUTATION = `
mutation SubmitQuizAnswer($submissionId: ID!, $input: SubmitQuizAnswerInput!) {
  submitQuizAnswer(submissionId: $submissionId, input: $input) {${RESPONSE_FIELDS}
  }
}
`;

const UPDATE_ANSWER_MUTATION = `
mutation UpdateQuizAnswer($responseId: ID!, $input: UpdateQuizAnswerInput!) {
  updateQuizAnswer(responseId: $responseId, input: $input) {${RESPONSE_FIELDS}
  }
}
`;

const QUIZ_RESULTS_QUERY = `
query QuizResults($quizId: ID!) {
  quizResults(quizId: $quizId) {
    __typename
    questions {
      __typename
      responseCount
      ... on MapPinQuestionResults {
        fullPointsCount
        averagePoints
        averageDistance
        pins {
          position { x y }
          pointsEarned
          distance
        }
      }
    }
  }
}
`;

const QUIZ_QUESTIONS_QUERY = `
query QuizQuestions($id: ID!) {
  quiz(id: $id) {
    id
    questions {
      __typename
      id
      questionOrder${MAP_PIN_QUESTION_FIELDS}
    }
  }
}
`;

/** The quiz's questions with their geometry (as a manager: always revealed). */
export function quizQuestions(baseUrl, token, quizId) {
    const response = graphqlRequest(baseUrl, QUIZ_QUESTIONS_QUERY, { id: quizId }, token, 'QuizQuestions');
    if (!checkGraphQLResponse(response, 'QuizQuestions')) {
        return null;
    }
    const data = parseResponse(response);
    return data && data.quiz ? data.quiz.questions : null;
}

/** The (assumed) map-pin challenge page. Returns the HTTP response. */
export function mappinPage(baseUrl, token, challengeId, name, extraParams) {
    const opName = name || 'ChallengePage';
    const response = graphqlRequest(baseUrl, MAPPIN_PAGE_QUERY, { challengeId }, token, opName, extraParams);
    checkGraphQLResponse(response, opName);
    return response;
}

export function startMappinSession(baseUrl, token, sessionId) {
    const response = graphqlRequest(baseUrl, START_MAPPIN_SESSION_MUTATION, { sessionId }, token, 'StartQuizSession');
    if (!checkGraphQLResponse(response, 'StartQuizSession')) {
        return null;
    }
    const data = parseResponse(response);
    return data ? data.startQuizSession : null;
}

function bodyOf(response) {
    try {
        return JSON.parse(response.body);
    } catch {
        return null;
    }
}

/**
 * Classifies an answer mutation: accepted (data, no errors), rejected (a
 * GraphQL error, e.g. validation), or error (HTTP/transport failure).
 */
export function answerResult(response, field) {
    const body = bodyOf(response);
    if (response.status !== 200 || !body) {
        return { status: 'error', message: `HTTP ${response.status} ${response.error || ''}`, data: null };
    }
    if (body.errors && body.errors.length > 0) {
        return {
            status: 'rejected',
            message: body.errors.map((e) => e.message).join('; '),
            field: body.errors[0].extensions && body.errors[0].extensions.field,
            data: null,
        };
    }
    return { status: 'accepted', message: '', data: body.data ? body.data[field] : null };
}

function answerRequest(baseUrl, token, query, variables, name) {
    return {
        method: 'POST',
        url: `${baseUrl}/graphql`,
        body: JSON.stringify({ query, variables }),
        params: {
            headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
            tags: { name },
        },
    };
}

export function submitPin(baseUrl, token, submissionId, questionId, pin, timeSpentSeconds, name) {
    const req = answerRequest(baseUrl, token, SUBMIT_ANSWER_MUTATION, {
        submissionId,
        input: { questionId, mapPosition: pin, timeSpentSeconds },
    }, name || 'SubmitPin');
    return answerResult(http.post(req.url, req.body, req.params), 'submitQuizAnswer');
}

/** Any SubmitQuizAnswerInput (invalid ones for the abuse cases). */
export function submitRaw(baseUrl, token, submissionId, input, name) {
    const req = answerRequest(baseUrl, token, SUBMIT_ANSWER_MUTATION, { submissionId, input }, name);
    return answerResult(http.post(req.url, req.body, req.params), 'submitQuizAnswer');
}

/** The same submit twice in parallel (a double tap). pins[i] per request. */
export function submitPinTwice(baseUrl, token, submissionId, questionId, pins, timeSpentSeconds, name) {
    const reqs = pins.map((pin) => answerRequest(baseUrl, token, SUBMIT_ANSWER_MUTATION, {
        submissionId,
        input: { questionId, mapPosition: pin, timeSpentSeconds },
    }, name));
    return http.batch(reqs).map((r) => answerResult(r, 'submitQuizAnswer'));
}

export function updatePin(baseUrl, token, responseId, pin) {
    const req = answerRequest(baseUrl, token, UPDATE_ANSWER_MUTATION, {
        responseId,
        input: { mapPosition: pin },
    }, 'UpdatePin');
    return answerResult(http.post(req.url, req.body, req.params), 'updateQuizAnswer');
}

export function submitPredefined(baseUrl, token, submissionId, questionId, answerId, timeSpentSeconds) {
    const req = answerRequest(baseUrl, token, SUBMIT_ANSWER_MUTATION, {
        submissionId,
        input: { questionId, selectedAnswerIds: [answerId], timeSpentSeconds },
    }, 'SubmitPredefined');
    return answerResult(http.post(req.url, req.body, req.params), 'submitQuizAnswer');
}

export function quizResults(baseUrl, adminToken, quizId, timeout) {
    const response = graphqlRequest(baseUrl, QUIZ_RESULTS_QUERY, { quizId }, adminToken, 'QuizResults',
        { tags: { name: 'QuizResults', kind: 'screen' }, timeout: timeout || '60s' });
    checkGraphQLResponse(response, 'QuizResults');
    return response;
}

// ---- Scoring oracle --------------------------------------------------------
// An independent implementation of notes/quiz-map-pin-question.md "Scoring"
// (not a port of quizgrading/mappin.go): POINT_RADIUS linear falloff rounded
// half away from zero (Go math.Round), POLYGON inside or on the boundary.

function roundHalfAway(x) {
    return x < 0 ? -Math.floor(-x + 0.5) : Math.floor(x + 0.5);
}

function onSegment(p, a, b) {
    const cross = (b.x - a.x) * (p.y - a.y) - (b.y - a.y) * (p.x - a.x);
    if (cross !== 0) {
        return false;
    }
    return Math.min(a.x, b.x) <= p.x && p.x <= Math.max(a.x, b.x)
        && Math.min(a.y, b.y) <= p.y && p.y <= Math.max(a.y, b.y);
}

/** Inside or on the boundary, integer arithmetic only. */
export function insidePolygon(p, poly) {
    const n = poly.length;
    for (let i = 0; i < n; i++) {
        if (onSegment(p, poly[i], poly[(i + 1) % n])) {
            return true;
        }
    }
    // Winding number: exact with integers, and independent of the crossing
    // rule the server uses
    let wn = 0;
    for (let i = 0; i < n; i++) {
        const a = poly[i];
        const b = poly[(i + 1) % n];
        const cross = (b.x - a.x) * (p.y - a.y) - (b.y - a.y) * (p.x - a.x);
        if (a.y <= p.y) {
            if (b.y > p.y && cross > 0) wn++;
        } else if (b.y <= p.y && cross < 0) {
            wn--;
        }
    }
    return wn !== 0;
}

/**
 * Expected { points, distance } for a pin on a question config
 * ({ scoringMode, points, target, full, zero, polygon }).
 */
export function expectedScore(cfg, pin) {
    if (cfg.scoringMode === 'POLYGON') {
        return { points: insidePolygon(pin, cfg.polygon) ? cfg.points : 0, distance: null };
    }
    const d = Math.hypot(pin.x - cfg.target.x, pin.y - cfg.target.y);
    let points;
    if (d <= cfg.full) {
        points = cfg.points;
    } else if (d >= cfg.zero) {
        points = 0;
    } else {
        points = roundHalfAway((cfg.points * (cfg.zero - d)) / (cfg.zero - cfg.full));
    }
    return { points, distance: d };
}

// k6's error code for a request that hit its timeout
const REQUEST_TIMEOUT = 1050;

/**
 * The map-pin page refetch a Firestore ping triggers, cancelled (timed out)
 * like the browser's abort when the next ping arrives; see
 * queries/challenge.js challengePageRefetch.
 * @returns {{cancelled: boolean, ok: boolean, data: object|null, error: string|null, durationMs: number}}
 */
export function mappinPageRefetch(baseUrl, token, challengeId, timeoutMs) {
    const response = graphqlRequest(baseUrl, MAPPIN_PAGE_QUERY, { challengeId }, token, 'ChallengePageRefetch', {
        tags: { name: 'ChallengePageRefetch', kind: 'refetch' },
        timeout: `${Math.max(1, Math.round(timeoutMs))}ms`,
    });
    if (response.error_code === REQUEST_TIMEOUT) {
        return { cancelled: true, ok: false, data: null, error: null, durationMs: response.timings.duration };
    }
    const body = bodyOf(response);
    const data = response.status === 200 && body && !body.errors ? body.data : null;
    const error = data ? null
        : `HTTP ${response.status}${response.error ? ` ${response.error}` : ''}${body && body.errors ? ` ${JSON.stringify(body.errors.map((e) => e.message))}` : ''}`;
    return { cancelled: false, ok: Boolean(data), data, error, durationMs: response.timings.duration };
}

/**
 * What a player's page reveals, for the reveal checks: the player's session
 * (id, state as reported), whether any MAP_PIN geometry was returned, and
 * whether any pointsEarned/distance was returned on a MapPinResponse.
 */
export function revealOf(data) {
    const quiz = data && data.challenge && data.challenge.quiz;
    if (!quiz) {
        return null;
    }
    const session = quiz.userActiveSession;
    let geometry = false;
    let points = false;
    let missingPoints = false;
    let missingGeometry = false;
    for (const sub of quiz.userSubmissions || []) {
        for (const q of sub.orderedQuestions || []) {
            if (q.__typename !== 'MapPinQuestion') continue;
            if (q.correctPosition !== null || q.correctArea !== null) geometry = true;
            else missingGeometry = true;
        }
        for (const r of sub.responses || []) {
            if (r.__typename !== 'MapPinResponse') continue;
            if (r.pointsEarned !== null || r.distance !== null) points = true;
            else if (sub.completedAt) missingPoints = true;
        }
    }
    return {
        sessionId: session ? session.id : 'none',
        state: session ? session.state : 'NONE',
        geometry, points, missingGeometry, missingPoints,
    };
}
