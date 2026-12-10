import { graphqlRequest, checkGraphQLResponse, parseResponse } from '../lib/graphql.js';

// Mirrors frontend/app/graphql/queries/pages/profile.gql with the
// AchievementBadgeFields, BrandingFields and ImageFields fragments inlined:
// the page that shows achievement progress (QuizCountAchievement
// totalItems/completedItemCount) after a quiz.
const IMAGE = 'url width height blurhash';
const PROFILE_PAGE_QUERY = `
query ProfilePage($ageFilter: LeaderboardFilter) {
  me {
    id
    name
    consentStatus {
      pendingConsents {
        __typename
        id
        key
        version
        title
        shortText
        url
        managementType
        managedBy
        isRequired
      }
    }
  }
  myCurrentProject {
    id
    name
    infoMessageStart
    infoMessageEnd
    branding {
      logoImage { ${IMAGE} }
      bannerImage { ${IMAGE} }
      rounding
    }
    achievements {
      __typename
      id
      name
      descriptionPending
      descriptionCompleted
      imagePendingObject { ${IMAGE} }
      imageCompletedObject { ${IMAGE} }
      hidden
      achievedAt
      celebratedAt
      points
      ... on ContentAchievement {
        totalItems
        completedItemCount
      }
      ... on StreakAchievement {
        totalItems
        completedItemCount
      }
      ... on QuizCountAchievement {
        totalItems
        completedItemCount
      }
    }
    myPoints
    leaderboard(entityType: PERSONS, filter: $ageFilter) {
      me {
        rank
      }
    }
    myTeam {
      superTeam {
        id
        name
        color
        image { url blurhash }
      }
    }
  }
}
`;

/** The profile page; returns the parsed data (or null). */
export function profilePage(baseUrl, token, name) {
    const opName = name || 'ProfilePage';
    const response = graphqlRequest(baseUrl, PROFILE_PAGE_QUERY, {}, token, opName);
    checkGraphQLResponse(response, opName);
    return parseResponse(response);
}
