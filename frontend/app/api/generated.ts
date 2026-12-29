import gql from 'graphql-tag';
import * as Urql from '@urql/vue';
export type Maybe<T> = T | null;
export type InputMaybe<T> = Maybe<T>;
export type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
export type MakeOptional<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]?: Maybe<T[SubKey]> };
export type MakeMaybe<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]: Maybe<T[SubKey]> };
export type MakeEmpty<T extends { [key: string]: unknown }, K extends keyof T> = { [_ in K]?: never };
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
export type Omit<T, K extends keyof T> = Pick<T, Exclude<keyof T, K>>;
/** All built-in and custom scalars, mapped to their actual values */
export type Scalars = {
  ID: { input: string; output: string; }
  String: { input: string; output: string; }
  Boolean: { input: boolean; output: boolean; }
  Int: { input: number; output: number; }
  Float: { input: number; output: number; }
  Date: { input: any; output: any; }
  DateTime: { input: any; output: any; }
  HTML: { input: any; output: any; }
  JSON: { input: any; output: any; }
  Markdown: { input: any; output: any; }
  Upload: { input: any; output: any; }
};

export type Achievement = {
  achievedAt?: Maybe<Scalars['DateTime']['output']>;
  awardableFrom?: Maybe<Scalars['DateTime']['output']>;
  awardedUserCount: Scalars['Int']['output'];
  celebratedAt?: Maybe<Scalars['DateTime']['output']>;
  challenge?: Maybe<Challenge>;
  descriptionCompleted: Scalars['String']['output'];
  descriptionPending: Scalars['String']['output'];
  event?: Maybe<Event>;
  hidden: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  /** @deprecated Use imageCompletedObject instead */
  imageCompleted: Scalars['String']['output'];
  imageCompletedObject: Image;
  /** @deprecated Use imagePendingObject instead */
  imagePending: Scalars['String']['output'];
  imagePendingObject: Image;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  translationStatus: Array<TranslationFieldStatus>;
};

export type AchievementConnection = {
  __typename?: 'AchievementConnection';
  edges: Array<AchievementEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type AchievementEdge = {
  __typename?: 'AchievementEdge';
  cursor: Scalars['String']['output'];
  node: Achievement;
};

export type AchievementFilter = {
  eventId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
};

/**
 * Which users to add to a project: either everyone (`all: true`) or an age range
 * (`minAge` and/or `maxAge`, both inclusive), never both and never neither.
 * Age is the current year minus the birth year, as in `UserFilter`.
 */
export type AddUsersToProjectTargetInput = {
  all?: InputMaybe<Scalars['Boolean']['input']>;
  maxAge?: InputMaybe<Scalars['Int']['input']>;
  minAge?: InputMaybe<Scalars['Int']['input']>;
};

export type AdminAchievementItemProgress = {
  __typename?: 'AdminAchievementItemProgress';
  completeBy?: Maybe<Scalars['DateTime']['output']>;
  completed: Scalars['Boolean']['output'];
  completedAt?: Maybe<Scalars['DateTime']['output']>;
  completedWithinDeadline?: Maybe<Scalars['Boolean']['output']>;
  contentItem: ContentItem;
};

export type AdminAchievementProgress = {
  __typename?: 'AdminAchievementProgress';
  achievement: Achievement;
  alreadyAwarded: Scalars['Boolean']['output'];
  awardedAt?: Maybe<Scalars['DateTime']['output']>;
  completedCount: Scalars['Int']['output'];
  items: Array<AdminAchievementItemProgress>;
  totalCount: Scalars['Int']['output'];
};

export type AdminDashboardStats = {
  __typename?: 'AdminDashboardStats';
  activeProjectsCount: Scalars['Int']['output'];
  newUsersLast7Days: Scalars['Int']['output'];
  totalChallenges: Scalars['Int']['output'];
  totalPointsAwarded: Scalars['Int']['output'];
  totalProjects: Scalars['Int']['output'];
  totalUsers: Scalars['Int']['output'];
};

export type AdminExternalContentEvent = {
  __typename?: 'AdminExternalContentEvent';
  consumedAt?: Maybe<Scalars['DateTime']['output']>;
  contentProgress?: Maybe<Scalars['Float']['output']>;
  id: Scalars['ID']['output'];
  planId: Scalars['String']['output'];
  receivedAt: Scalars['DateTime']['output'];
  source: Scalars['String']['output'];
  taskId: Scalars['String']['output'];
};

export type AgeGroupStats = {
  __typename?: 'AgeGroupStats';
  ageGroup: Scalars['String']['output'];
  averageScore: Scalars['Float']['output'];
  userCount: Scalars['Int']['output'];
};

export type AgeRange = {
  __typename?: 'AgeRange';
  max: Scalars['Int']['output'];
  min: Scalars['Int']['output'];
};

export type AgeRangeInput = {
  max: Scalars['Int']['input'];
  min: Scalars['Int']['input'];
};

export type AssignRoleInput = {
  role: RoleType;
  scopeId?: InputMaybe<Scalars['ID']['input']>;
  scopeType?: InputMaybe<ScopeType>;
  userId: Scalars['ID']['input'];
};

export type AsyncBulkScoreAdjustmentByTargetInput = {
  distributionMode: TeamScoreDistributionMode;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
  reason?: InputMaybe<Scalars['String']['input']>;
  target: EnrollmentTargetInput;
};

export type AsyncBulkScoreAdjustmentInput = {
  adjustments: Array<BulkScoreAdjustmentItemInput>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  projectId: Scalars['ID']['input'];
};

export type Branding = {
  __typename?: 'Branding';
  /** @deprecated Use bannerImage instead */
  banner?: Maybe<Scalars['String']['output']>;
  bannerImage?: Maybe<Image>;
  colors: Colors;
  /** @deprecated Use logoImage instead */
  logo?: Maybe<Scalars['String']['output']>;
  logoImage?: Maybe<Image>;
  rounding: Scalars['Int']['output'];
};

export type BrandingInput = {
  banner?: InputMaybe<Scalars['String']['input']>;
  colors: ColorsInput;
  logo?: InputMaybe<Scalars['String']['input']>;
  rounding: Scalars['Int']['input'];
};

export type BulkJob = {
  __typename?: 'BulkJob';
  completedAt?: Maybe<Scalars['DateTime']['output']>;
  createdAt: Scalars['DateTime']['output'];
  errorMessage?: Maybe<Scalars['String']['output']>;
  failureCount: Scalars['Int']['output'];
  id: Scalars['ID']['output'];
  operationType: Scalars['String']['output'];
  processedCount: Scalars['Int']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  status: BulkJobStatus;
  successCount: Scalars['Int']['output'];
  totalCount: Scalars['Int']['output'];
};

export type BulkJobConnection = {
  __typename?: 'BulkJobConnection';
  edges: Array<BulkJobEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type BulkJobEdge = {
  __typename?: 'BulkJobEdge';
  cursor: Scalars['String']['output'];
  node: BulkJob;
};

export type BulkJobFilter = {
  createdBy?: InputMaybe<Scalars['ID']['input']>;
  operationType?: InputMaybe<Scalars['String']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  status?: InputMaybe<BulkJobStatus>;
};

export enum BulkJobStatus {
  Completed = 'COMPLETED',
  Failed = 'FAILED',
  Pending = 'PENDING',
  Processing = 'PROCESSING'
}

export type BulkScoreAdjustmentItemInput = {
  points: Scalars['Int']['input'];
  reason?: InputMaybe<Scalars['String']['input']>;
  userId: Scalars['ID']['input'];
};

export type Challenge = {
  buttonText?: Maybe<Scalars['String']['output']>;
  completionCount: Scalars['Int']['output'];
  description: Scalars['HTML']['output'];
  endTime?: Maybe<Scalars['DateTime']['output']>;
  event?: Maybe<Event>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  project: Project;
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  requiresSuperTeamMembership: Scalars['Boolean']['output'];
  requiresTeamMembership: Scalars['Boolean']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  userCompletedAt?: Maybe<Scalars['DateTime']['output']>;
  userEnrolledAt?: Maybe<Scalars['DateTime']['output']>;
  visibleAt?: Maybe<Scalars['DateTime']['output']>;
};

export type ChallengeConnection = {
  __typename?: 'ChallengeConnection';
  edges: Array<ChallengeEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ChallengeEdge = {
  __typename?: 'ChallengeEdge';
  cursor: Scalars['String']['output'];
  node: Challenge;
};

export type ChallengeFilter = {
  challengeType?: InputMaybe<ChallengeType>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  publishedAfter?: InputMaybe<Scalars['DateTime']['input']>;
  publishedBefore?: InputMaybe<Scalars['DateTime']['input']>;
};

export enum ChallengeType {
  External = 'EXTERNAL',
  Plugin = 'PLUGIN',
  Quiz = 'QUIZ',
  Simple = 'SIMPLE'
}

export type Church = {
  __typename?: 'Church';
  category: ChurchCategory;
  country: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  name: Scalars['String']['output'];
};

export type ChurchAdminStatistics = {
  __typename?: 'ChurchAdminStatistics';
  ageGroups: Array<AgeGroupStats>;
  churchId: Scalars['ID']['output'];
  churchName: Scalars['String']['output'];
  lastUpdatedAt: Scalars['DateTime']['output'];
  projectId: Scalars['ID']['output'];
  projectName: Scalars['String']['output'];
  totalUsersInTeams: Scalars['Int']['output'];
  userScores: Array<UserScore>;
};

export enum ChurchCategory {
  L = 'L',
  S = 'S',
  Xl = 'XL'
}

export type ChurchConnection = {
  __typename?: 'ChurchConnection';
  edges: Array<ChurchEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ChurchEdge = {
  __typename?: 'ChurchEdge';
  cursor: Scalars['String']['output'];
  node: Church;
};

export type ChurchFilter = {
  category?: InputMaybe<ChurchCategory>;
  country?: InputMaybe<Scalars['String']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type ChurchInProjectInput = {
  churchId: Scalars['ID']['input'];
  projectId: Scalars['ID']['input'];
};

export type ColorSet = {
  __typename?: 'ColorSet';
  accent: Scalars['String']['output'];
  accentContrast: Scalars['String']['output'];
  backgroundDefault: Scalars['String']['output'];
  backgroundIndent: Scalars['String']['output'];
  backgroundRaised: Scalars['String']['output'];
  borderDefault: Scalars['String']['output'];
  onAccent: Scalars['String']['output'];
  shadowBlank: Scalars['String']['output'];
  shadowDefault: Scalars['String']['output'];
  textDefault: Scalars['String']['output'];
  textHint: Scalars['String']['output'];
  textMuted: Scalars['String']['output'];
};

export type ColorSetInput = {
  accent: Scalars['String']['input'];
  accentContrast: Scalars['String']['input'];
  backgroundDefault: Scalars['String']['input'];
  backgroundIndent: Scalars['String']['input'];
  backgroundRaised: Scalars['String']['input'];
  borderDefault: Scalars['String']['input'];
  onAccent: Scalars['String']['input'];
  shadowBlank: Scalars['String']['input'];
  shadowDefault: Scalars['String']['input'];
  textDefault: Scalars['String']['input'];
  textHint: Scalars['String']['input'];
  textMuted: Scalars['String']['input'];
};

export type Colors = {
  __typename?: 'Colors';
  dark: ColorSet;
  light: ColorSet;
};

export type ColorsInput = {
  dark: ColorSetInput;
  light: ColorSetInput;
};

export type Consent = {
  __typename?: 'Consent';
  archivedAt?: Maybe<Scalars['DateTime']['output']>;
  body: MarkdownText;
  id: Scalars['ID']['output'];
  isRequired: Scalars['Boolean']['output'];
  key: Scalars['String']['output'];
  managedBy?: Maybe<Scalars['String']['output']>;
  managementType: ConsentManagementType;
  project?: Maybe<Project>;
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  shortText: Scalars['String']['output'];
  title: Scalars['String']['output'];
  translationStatus: Array<TranslationFieldStatus>;
  url?: Maybe<Scalars['String']['output']>;
  userHistory: Array<UserConsentHistoryEntry>;
  version: Scalars['Int']['output'];
};

export enum ConsentAction {
  Accepted = 'ACCEPTED',
  Rejected = 'REJECTED'
}

export enum ConsentManagementType {
  Local = 'LOCAL',
  Remote = 'REMOTE'
}

export type ConsentStatus = {
  __typename?: 'ConsentStatus';
  acceptedConsents: Array<UserConsent>;
  pendingConsents: Array<Consent>;
  rejectedConsents: Array<UserConsent>;
};

export type ContentAchievement = Achievement & {
  __typename?: 'ContentAchievement';
  achievedAt?: Maybe<Scalars['DateTime']['output']>;
  awardableFrom?: Maybe<Scalars['DateTime']['output']>;
  awardedUserCount: Scalars['Int']['output'];
  celebratedAt?: Maybe<Scalars['DateTime']['output']>;
  challenge?: Maybe<Challenge>;
  completedItemCount: Scalars['Int']['output'];
  descriptionCompleted: Scalars['String']['output'];
  descriptionPending: Scalars['String']['output'];
  event?: Maybe<Event>;
  hidden: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  /** @deprecated Use imageCompletedObject instead */
  imageCompleted: Scalars['String']['output'];
  imageCompletedObject: Image;
  /** @deprecated Use imagePendingObject instead */
  imagePending: Scalars['String']['output'];
  imagePendingObject: Image;
  items: Array<ContentItem>;
  name: Scalars['String']['output'];
  nextItem?: Maybe<ContentItem>;
  notificationText: Scalars['String']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  totalItems: Scalars['Int']['output'];
  translationStatus: Array<TranslationFieldStatus>;
  userCompletedItems: Array<ContentItem>;
};

export type ContentItem = {
  __typename?: 'ContentItem';
  externalContent: ExternalContent;
  id: Scalars['ID']['output'];
  sortOrder: Scalars['Int']['output'];
};

export type ContentItemInput = {
  externalContentId: Scalars['ID']['input'];
};

export type CreateChallengeInput = {
  allowSelfCompletion?: InputMaybe<Scalars['Boolean']['input']>;
  buttonText?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['HTML']['input']>;
  endTime?: InputMaybe<Scalars['DateTime']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  notificationText?: InputMaybe<Scalars['String']['input']>;
  pluginChallengeId?: InputMaybe<Scalars['String']['input']>;
  publishedAt?: InputMaybe<Scalars['DateTime']['input']>;
  requiresSuperTeamMembership?: InputMaybe<Scalars['Boolean']['input']>;
  requiresTeamMembership?: InputMaybe<Scalars['Boolean']['input']>;
  type: ChallengeType;
  url?: InputMaybe<Scalars['String']['input']>;
  visibleAt?: InputMaybe<Scalars['DateTime']['input']>;
};

export type CreateChurchInput = {
  category: ChurchCategory;
  country: Scalars['String']['input'];
  name: Scalars['String']['input'];
};

export type CreateContentAchievementFromExternalContentInput = {
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted: Scalars['String']['input'];
  descriptionPending: Scalars['String']['input'];
  eventId?: InputMaybe<Scalars['ID']['input']>;
  externalContentIds: Array<Scalars['ID']['input']>;
  hidden: Scalars['Boolean']['input'];
  imageCompleted: Scalars['String']['input'];
  imagePending: Scalars['String']['input'];
  name: Scalars['String']['input'];
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
};

export type CreateContentAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted: Scalars['String']['input'];
  descriptionPending: Scalars['String']['input'];
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden: Scalars['Boolean']['input'];
  imageCompleted: Scalars['String']['input'];
  imagePending: Scalars['String']['input'];
  items: Array<ContentItemInput>;
  name: Scalars['String']['input'];
  notificationText: Scalars['String']['input'];
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
};

export type CreateEventInput = {
  description: Scalars['String']['input'];
  endDate: Scalars['DateTime']['input'];
  name: Scalars['String']['input'];
  startDate: Scalars['DateTime']['input'];
};

export type CreateExternalLinkInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  projectId: Scalars['ID']['input'];
  title: Scalars['String']['input'];
  url: Scalars['String']['input'];
};

export type CreateLeaderboardConfigInput = {
  entityType: LeaderboardEntityType;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  filter?: InputMaybe<LeaderboardFilter>;
  isActive?: InputMaybe<Scalars['Boolean']['input']>;
  limitMode?: InputMaybe<LeaderboardLimitMode>;
  maxEntries?: InputMaybe<Scalars['Int']['input']>;
  name: Scalars['String']['input'];
  projectId: Scalars['ID']['input'];
  sortOrder?: InputMaybe<Scalars['Int']['input']>;
};

export type CreateOrderingItemInput = {
  correctOrder: Scalars['Int']['input'];
  itemText: Scalars['String']['input'];
};

export type CreatePredefinedAnswerInput = {
  answerOrder: Scalars['Int']['input'];
  answerText: Scalars['String']['input'];
  description?: InputMaybe<Scalars['String']['input']>;
  isCorrect: Scalars['Boolean']['input'];
};

export type CreateProjectInput = {
  branding: BrandingInput;
  description?: InputMaybe<Scalars['String']['input']>;
  endDate: Scalars['DateTime']['input'];
  infoMessage?: InputMaybe<Scalars['String']['input']>;
  infoMessageEnd?: InputMaybe<Scalars['DateTime']['input']>;
  infoMessageStart?: InputMaybe<Scalars['DateTime']['input']>;
  name: Scalars['String']['input'];
  rules?: InputMaybe<Scalars['String']['input']>;
  startDate: Scalars['DateTime']['input'];
};

export type CreateQuizAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted: Scalars['String']['input'];
  descriptionPending: Scalars['String']['input'];
  hidden: Scalars['Boolean']['input'];
  imageCompleted: Scalars['String']['input'];
  imagePending: Scalars['String']['input'];
  minScorePercentage?: InputMaybe<Scalars['Int']['input']>;
  name: Scalars['String']['input'];
  notificationText: Scalars['String']['input'];
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
  quizId: Scalars['ID']['input'];
  requireCompletion: Scalars['Boolean']['input'];
};

export type CreateQuizCountAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted: Scalars['String']['input'];
  descriptionPending: Scalars['String']['input'];
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden: Scalars['Boolean']['input'];
  imageCompleted: Scalars['String']['input'];
  imagePending: Scalars['String']['input'];
  name: Scalars['String']['input'];
  notificationText: Scalars['String']['input'];
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
  quizIds: Array<Scalars['ID']['input']>;
  requiredCount: Scalars['Int']['input'];
};

export type CreateQuizInput = {
  allowRetakes: Scalars['Boolean']['input'];
  challengeId: Scalars['ID']['input'];
  completionPoints: Scalars['Int']['input'];
  description: Scalars['String']['input'];
  endTime?: InputMaybe<Scalars['DateTime']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  projectId: Scalars['ID']['input'];
  randomizeQuestions: Scalars['Boolean']['input'];
  revealCorrectAnswers: Scalars['Boolean']['input'];
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
};

export type CreateQuizQuestionInput = {
  allowMultipleSelection?: InputMaybe<Scalars['Boolean']['input']>;
  answerLabelStyle?: InputMaybe<QuizAnswerLabelStyle>;
  bettingEnabled?: InputMaybe<Scalars['Boolean']['input']>;
  bettingMaxAbsolute?: InputMaybe<Scalars['Int']['input']>;
  bettingMaxPercentage?: InputMaybe<Scalars['Float']['input']>;
  bettingMinAbsolute?: InputMaybe<Scalars['Int']['input']>;
  bettingMinPercentage?: InputMaybe<Scalars['Float']['input']>;
  bettingMultiplierCorrect?: InputMaybe<Scalars['Float']['input']>;
  bettingMultiplierWrong?: InputMaybe<Scalars['Float']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  mapPin?: InputMaybe<MapPinConfigInput>;
  maxValue?: InputMaybe<Scalars['Float']['input']>;
  minValue?: InputMaybe<Scalars['Float']['input']>;
  orderingItems?: InputMaybe<Array<CreateOrderingItemInput>>;
  points?: InputMaybe<Scalars['Int']['input']>;
  predefinedAnswers?: InputMaybe<Array<CreatePredefinedAnswerInput>>;
  questionOrder: Scalars['Int']['input'];
  questionText: Scalars['String']['input'];
  questionType: QuizQuestionType;
  stepValue?: InputMaybe<Scalars['Float']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
};

export type CreateQuizSessionInput = {
  finishAt?: InputMaybe<Scalars['DateTime']['input']>;
  lockAt?: InputMaybe<Scalars['DateTime']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  openAt?: InputMaybe<Scalars['DateTime']['input']>;
  quizId: Scalars['ID']['input'];
};

export type CreateScoreAdjustmentInput = {
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
  reason?: InputMaybe<Scalars['String']['input']>;
  userId: Scalars['ID']['input'];
};

export type CreateSimpleAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted: Scalars['String']['input'];
  descriptionPending: Scalars['String']['input'];
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden: Scalars['Boolean']['input'];
  imageCompleted: Scalars['String']['input'];
  imagePending: Scalars['String']['input'];
  name: Scalars['String']['input'];
  notificationText: Scalars['String']['input'];
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
};

export type CreateStreakAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted: Scalars['String']['input'];
  descriptionPending: Scalars['String']['input'];
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden: Scalars['Boolean']['input'];
  imageCompleted: Scalars['String']['input'];
  imagePending: Scalars['String']['input'];
  items: Array<ContentItemInput>;
  name: Scalars['String']['input'];
  notificationText: Scalars['String']['input'];
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
};

export type CreateSuperTeamInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  description: Scalars['String']['input'];
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  teamIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type CreateTeamInput = {
  description: Scalars['String']['input'];
  name: Scalars['String']['input'];
};

export type CreateTeamScoreAdjustmentInput = {
  distributionMode: TeamScoreDistributionMode;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  points: Scalars['Int']['input'];
  projectId: Scalars['ID']['input'];
  reason?: InputMaybe<Scalars['String']['input']>;
  teamId: Scalars['ID']['input'];
};

export type CreateUserInput = {
  age: Scalars['Int']['input'];
  churchId: Scalars['ID']['input'];
  email: Scalars['String']['input'];
  gender: Gender;
  membersId: Scalars['ID']['input'];
  name: Scalars['String']['input'];
};

export type CreateWebhookInput = {
  eventType: WebhookEventType;
  includeEventData?: InputMaybe<Scalars['Boolean']['input']>;
  includeUserData?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  projectId: Scalars['ID']['input'];
  secret?: InputMaybe<Scalars['String']['input']>;
  url: Scalars['String']['input'];
};

export type DeviceMetadata = {
  appVersion?: InputMaybe<Scalars['String']['input']>;
  contextUrl?: InputMaybe<Scalars['String']['input']>;
  locale?: InputMaybe<Scalars['String']['input']>;
  platform: Scalars['String']['input'];
  screenHeight: Scalars['Int']['input'];
  screenWidth: Scalars['Int']['input'];
  timezone?: InputMaybe<Scalars['String']['input']>;
  userAgent: Scalars['String']['input'];
};

export type EnrollmentTargetInput = {
  allProjectMembers?: InputMaybe<Scalars['ID']['input']>;
  churchInProject?: InputMaybe<ChurchInProjectInput>;
  superTeamIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  teamIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  userIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type Event = {
  __typename?: 'Event';
  challenges: Array<Challenge>;
  description: Scalars['String']['output'];
  endDate: Scalars['DateTime']['output'];
  id: Scalars['ID']['output'];
  /**
   * Ad-hoc leaderboard computed directly from the given entityType/filter at request time.
   * For named, admin-curated leaderboards, see `leaderboards` (LeaderboardConfig) instead.
   */
  leaderboard: LeaderboardConnection;
  /** Active leaderboard configs for this event (all configs, including inactive, for admins/superadmins). */
  leaderboards: Array<LeaderboardConfig>;
  name: Scalars['String']['output'];
  parentProject: Project;
  startDate: Scalars['DateTime']['output'];
  translationStatus: Array<TranslationFieldStatus>;
};


export type EventLeaderboardArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  entityType: LeaderboardEntityType;
  filter?: InputMaybe<LeaderboardFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};

export type EventConnection = {
  __typename?: 'EventConnection';
  edges: Array<EventEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type EventEdge = {
  __typename?: 'EventEdge';
  cursor: Scalars['String']['output'];
  node: Event;
};

export type EventFilter = {
  endDateAfter?: InputMaybe<Scalars['DateTime']['input']>;
  endDateBefore?: InputMaybe<Scalars['DateTime']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  startDateAfter?: InputMaybe<Scalars['DateTime']['input']>;
  startDateBefore?: InputMaybe<Scalars['DateTime']['input']>;
};

export enum ExportFormat {
  Csv = 'CSV',
  Excel = 'EXCEL',
  Json = 'JSON'
}

export type ExternalChallenge = Challenge & {
  __typename?: 'ExternalChallenge';
  buttonText: Scalars['String']['output'];
  completionCount: Scalars['Int']['output'];
  description: Scalars['HTML']['output'];
  endTime?: Maybe<Scalars['DateTime']['output']>;
  event?: Maybe<Event>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  project: Project;
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  requiresSuperTeamMembership: Scalars['Boolean']['output'];
  requiresTeamMembership: Scalars['Boolean']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  url: Scalars['String']['output'];
  userCompletedAt?: Maybe<Scalars['DateTime']['output']>;
  userEnrolledAt?: Maybe<Scalars['DateTime']['output']>;
  visibleAt?: Maybe<Scalars['DateTime']['output']>;
};

export type ExternalContent = {
  __typename?: 'ExternalContent';
  contentId?: Maybe<Scalars['String']['output']>;
  contentType: ExternalContentType;
  createdAt: Scalars['DateTime']['output'];
  id: Scalars['ID']['output'];
  planId: Scalars['String']['output'];
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  source: Scalars['String']['output'];
  syncedAt: Scalars['DateTime']['output'];
  taskId: Scalars['String']['output'];
  title?: Maybe<Scalars['String']['output']>;
  translations: Array<ExternalContentTranslation>;
  updatedAt: Scalars['DateTime']['output'];
  url?: Maybe<Scalars['String']['output']>;
};

export type ExternalContentConnection = {
  __typename?: 'ExternalContentConnection';
  edges: Array<ExternalContentEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ExternalContentEdge = {
  __typename?: 'ExternalContentEdge';
  cursor: Scalars['String']['output'];
  node: ExternalContent;
};

export type ExternalContentFilter = {
  contentId?: InputMaybe<Scalars['String']['input']>;
  contentType?: InputMaybe<ExternalContentType>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  planId?: InputMaybe<Scalars['String']['input']>;
  publishedAfter?: InputMaybe<Scalars['DateTime']['input']>;
  publishedBefore?: InputMaybe<Scalars['DateTime']['input']>;
  source?: InputMaybe<Scalars['String']['input']>;
  taskId?: InputMaybe<Scalars['String']['input']>;
};

export enum ExternalContentSortBy {
  CreatedAtAsc = 'CREATED_AT_ASC',
  CreatedAtDesc = 'CREATED_AT_DESC',
  PublishedAtAsc = 'PUBLISHED_AT_ASC',
  PublishedAtDesc = 'PUBLISHED_AT_DESC'
}

export type ExternalContentTranslation = {
  __typename?: 'ExternalContentTranslation';
  languageCode: Scalars['String']['output'];
  title?: Maybe<Scalars['String']['output']>;
};

export enum ExternalContentType {
  Article = 'ARTICLE',
  BibleVerse = 'BIBLE_VERSE',
  BookChapter = 'BOOK_CHAPTER',
  ExternalLink = 'EXTERNAL_LINK',
  Media = 'MEDIA',
  Quiz = 'QUIZ',
  Song = 'SONG',
  Text = 'TEXT'
}

export type ExternalLink = {
  __typename?: 'ExternalLink';
  createdAt: Scalars['DateTime']['output'];
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  sortOrder: Scalars['Int']['output'];
  title: Scalars['String']['output'];
  translationStatus: Array<TranslationFieldStatus>;
  updatedAt: Scalars['DateTime']['output'];
  url: Scalars['String']['output'];
};

export type FeedbackConnection = {
  __typename?: 'FeedbackConnection';
  edges: Array<FeedbackEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type FeedbackEdge = {
  __typename?: 'FeedbackEdge';
  cursor: Scalars['String']['output'];
  node: UserFeedback;
};

export type FeedbackFilter = {
  handled?: InputMaybe<Scalars['Boolean']['input']>;
  platform?: InputMaybe<Scalars['String']['input']>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  userId?: InputMaybe<Scalars['ID']['input']>;
};

export type FileUpload = {
  __typename?: 'FileUpload';
  blurhash?: Maybe<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  fileSize: Scalars['Int']['output'];
  filename: Scalars['String']['output'];
  height?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  mimeType: Scalars['String']['output'];
  publicUrl: Scalars['String']['output'];
  storedFilename: Scalars['String']['output'];
  uploadedBy: Scalars['ID']['output'];
  width?: Maybe<Scalars['Int']['output']>;
};

export type FirebaseTokenResponse = {
  __typename?: 'FirebaseTokenResponse';
  expiresIn: Scalars['Int']['output'];
  token: Scalars['String']['output'];
};

export type FixMissingContentProgressResult = {
  __typename?: 'FixMissingContentProgressResult';
  achievementsAwarded: Scalars['Int']['output'];
  progressRecordsCreated: Scalars['Int']['output'];
  usersFixed: Scalars['Int']['output'];
};

export enum ForwardDestination {
  BccMediaSupport = 'BCC_MEDIA_SUPPORT',
  SsfTicket = 'SSF_TICKET'
}

export type FreeTextGroup = {
  __typename?: 'FreeTextGroup';
  count: Scalars['Int']['output'];
  percentage: Scalars['Float']['output'];
  text: Scalars['String']['output'];
};

export type FreeTextQuestion = QuizQuestion & {
  __typename?: 'FreeTextQuestion';
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  points?: Maybe<Scalars['Int']['output']>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
};

/**
 * Not graded. Grouped by a normalised form (trimmed, whitespace collapsed,
 * case-folded), labelled with the most common original spelling.
 */
export type FreeTextQuestionResults = QuizQuestionResults & {
  __typename?: 'FreeTextQuestionResults';
  distinctCount: Scalars['Int']['output'];
  /** Groups, most common first. */
  groups: Array<FreeTextGroup>;
  question: QuizQuestion;
  responseCount: Scalars['Int']['output'];
  /** Every answer as submitted, for the expanded view. */
  responses: Array<Scalars['String']['output']>;
};

export type FreeTextResponse = QuizResponse & {
  __typename?: 'FreeTextResponse';
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  textResponse: Scalars['String']['output'];
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type GdprEraseUserInput = {
  /**
   * Retyped by the superadmin (case and extra spaces ignored). For a userId
   * target: the person's full name. For a membersId or personUuid target: that
   * identifier (the name is never revealed for lookups by identifier).
   */
  confirmation: Scalars['String']['input'];
  target: GdprErasureTarget;
};

/** Rows that an erasure deletes (or deleted), by category. */
export type GdprErasureCounts = {
  __typename?: 'GdprErasureCounts';
  achievements: Scalars['Int']['output'];
  authSessions: Scalars['Int']['output'];
  challengeRecords: Scalars['Int']['output'];
  consentRecords: Scalars['Int']['output'];
  contentEvents: Scalars['Int']['output'];
  feedback: Scalars['Int']['output'];
  memberships: Scalars['Int']['output'];
  pendingConsentEvents: Scalars['Int']['output'];
  progressRecords: Scalars['Int']['output'];
  pushRecords: Scalars['Int']['output'];
  quizRecords: Scalars['Int']['output'];
  roles: Scalars['Int']['output'];
  scoreEntries: Scalars['Int']['output'];
  totalPoints: Scalars['Int']['output'];
  webhookLogs: Scalars['Int']['output'];
};

export type GdprErasurePreview = {
  __typename?: 'GdprErasurePreview';
  /** Set when this person was erased before. */
  alreadyErasedAt?: Maybe<Scalars['DateTime']['output']>;
  counts: GdprErasureCounts;
  membersId?: Maybe<Scalars['ID']['output']>;
  /**
   * The name to retype. Only set for a userId target of a user that is not
   * erased. Null for membersId and personUuid targets: those never reveal the
   * name and are confirmed by retyping the identifier.
   */
  name?: Maybe<Scalars['String']['output']>;
  personUuid?: Maybe<Scalars['ID']['output']>;
  /** The matching user, if the person has a user row. */
  userId?: Maybe<Scalars['ID']['output']>;
};

export type GdprErasureResult = {
  __typename?: 'GdprErasureResult';
  counts: GdprErasureCounts;
  erasureId: Scalars['ID']['output'];
  userId?: Maybe<Scalars['ID']['output']>;
};

/** Who to erase. Give exactly one identifier. */
export type GdprErasureTarget = {
  /** Numeric BCC Members person id. */
  membersId?: InputMaybe<Scalars['ID']['input']>;
  /** Members / Brunstad TV person UUID. */
  personUuid?: InputMaybe<Scalars['ID']['input']>;
  userId?: InputMaybe<Scalars['ID']['input']>;
};

export enum Gender {
  Female = 'FEMALE',
  Male = 'MALE'
}

export type GrantQuizSessionAccessInput = {
  allProjectUsers?: InputMaybe<Scalars['Boolean']['input']>;
  churchIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  sessionId: Scalars['ID']['input'];
  superTeamIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  teamIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  userIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type Image = {
  __typename?: 'Image';
  blurhash?: Maybe<Scalars['String']['output']>;
  height?: Maybe<Scalars['Int']['output']>;
  url: Scalars['String']['output'];
  width?: Maybe<Scalars['Int']['output']>;
};

export type JsonQuestion = QuizQuestion & {
  __typename?: 'JsonQuestion';
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  points?: Maybe<Scalars['Int']['output']>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
};

/**
 * Arbitrary structured data, so only a count. Kept in the list so question
 * numbering stays intact.
 */
export type JsonQuestionResults = QuizQuestionResults & {
  __typename?: 'JsonQuestionResults';
  question: QuizQuestion;
  responseCount: Scalars['Int']['output'];
};

export type JsonResponse = QuizResponse & {
  __typename?: 'JsonResponse';
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  jsonResponse: Scalars['JSON']['output'];
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type LeaderboardConfig = {
  __typename?: 'LeaderboardConfig';
  createdAt: Scalars['DateTime']['output'];
  entityType: LeaderboardEntityType;
  event?: Maybe<Event>;
  filter?: Maybe<LeaderboardFilterView>;
  id: Scalars['ID']['output'];
  isActive: Scalars['Boolean']['output'];
  /**
   * The finished leaderboard, capped before pagination. With no page size, returns
   * the automatic church-size limit, the manual maxEntries limit, or 100 entries
   * when the manual limit is null.
   */
  leaderboard: LeaderboardConnection;
  limitMode: LeaderboardLimitMode;
  maxEntries?: Maybe<Scalars['Int']['output']>;
  name: Scalars['String']['output'];
  project: Project;
  sortOrder: Scalars['Int']['output'];
  updatedAt: Scalars['DateTime']['output'];
};


export type LeaderboardConfigLeaderboardArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};

export type LeaderboardConfigConnection = {
  __typename?: 'LeaderboardConfigConnection';
  edges: Array<LeaderboardConfigEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type LeaderboardConfigEdge = {
  __typename?: 'LeaderboardConfigEdge';
  cursor: Scalars['String']['output'];
  node: LeaderboardConfig;
};

export type LeaderboardConfigFilter = {
  eventId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  isActive?: InputMaybe<Scalars['Boolean']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
};

export type LeaderboardConnection = {
  __typename?: 'LeaderboardConnection';
  edges: Array<LeaderboardEdge>;
  me?: Maybe<LeaderboardEntry>;
  /**
   * Nearest same-church entries ranked above the viewer on a PERSONS leaderboard.
   * Empty for other entity types or when the viewer isn't on the board.
   */
  nearestChurchRivals: Array<LeaderboardEntry>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};


export type LeaderboardConnectionNearestChurchRivalsArgs = {
  first?: InputMaybe<Scalars['Int']['input']>;
};

export type LeaderboardEdge = {
  __typename?: 'LeaderboardEdge';
  cursor: Scalars['String']['output'];
  node: LeaderboardEntry;
};

export enum LeaderboardEntityType {
  Churches = 'CHURCHES',
  Persons = 'PERSONS',
  Superteams = 'SUPERTEAMS',
  Teams = 'TEAMS'
}

export type LeaderboardEntry = {
  __typename?: 'LeaderboardEntry';
  description: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  lastScoreAt?: Maybe<Scalars['DateTime']['output']>;
  name: Scalars['String']['output'];
  rank?: Maybe<Scalars['Int']['output']>;
  score: Scalars['Int']['output'];
  tags: Array<LeaderboardEntryTag>;
};

export enum LeaderboardEntryTag {
  Admin = 'ADMIN',
  Me = 'ME',
  TeamLead = 'TEAM_LEAD'
}

export type LeaderboardFilter = {
  ageRange?: InputMaybe<AgeRangeInput>;
  churchCategory?: InputMaybe<ChurchCategory>;
  churchId?: InputMaybe<Scalars['ID']['input']>;
  country?: InputMaybe<Scalars['String']['input']>;
  gender?: InputMaybe<Gender>;
  maxScore?: InputMaybe<Scalars['Int']['input']>;
  minScore?: InputMaybe<Scalars['Int']['input']>;
  myChurch?: InputMaybe<Scalars['Boolean']['input']>;
  mySuperTeam?: InputMaybe<Scalars['Boolean']['input']>;
  myTeam?: InputMaybe<Scalars['Boolean']['input']>;
  superTeamId?: InputMaybe<Scalars['ID']['input']>;
  teamId?: InputMaybe<Scalars['ID']['input']>;
};

/**
 * Read-only mirror of the `LeaderboardFilter` input, applied to this leaderboard.
 * Kept as a separate type because GraphQL doesn't allow an `input` type as an output field's
 * type — mirrors the AgeRange/AgeRangeInput pattern already used elsewhere in this schema.
 */
export type LeaderboardFilterView = {
  __typename?: 'LeaderboardFilterView';
  ageRange?: Maybe<AgeRange>;
  churchCategory?: Maybe<ChurchCategory>;
  churchId?: Maybe<Scalars['ID']['output']>;
  country?: Maybe<Scalars['String']['output']>;
  gender?: Maybe<Gender>;
  maxScore?: Maybe<Scalars['Int']['output']>;
  minScore?: Maybe<Scalars['Int']['output']>;
  myChurch?: Maybe<Scalars['Boolean']['output']>;
  mySuperTeam?: Maybe<Scalars['Boolean']['output']>;
  myTeam?: Maybe<Scalars['Boolean']['output']>;
  superTeamId?: Maybe<Scalars['ID']['output']>;
  teamId?: Maybe<Scalars['ID']['output']>;
};

export enum LeaderboardLimitMode {
  /** Top N filtered church participants. Requires PERSONS and churchId. */
  ChurchSize = 'CHURCH_SIZE',
  Manual = 'MANUAL'
}

export type MapPinConfigInput = {
  fullPointsRadius?: InputMaybe<Scalars['Int']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  mapHeight: Scalars['Int']['input'];
  mapWidth: Scalars['Int']['input'];
  polygon?: InputMaybe<Array<MapPointInput>>;
  scoringMode: MapPinScoringMode;
  target?: InputMaybe<MapPointInput>;
  zeroPointsRadius?: InputMaybe<Scalars['Int']['input']>;
};

export type MapPinQuestion = QuizQuestion & {
  __typename?: 'MapPinQuestion';
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  correctArea?: Maybe<Array<MapPoint>>;
  correctPosition?: Maybe<MapPoint>;
  description?: Maybe<Scalars['String']['output']>;
  fullPointsRadius?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  mapHeight: Scalars['Int']['output'];
  mapImage?: Maybe<Image>;
  mapWidth: Scalars['Int']['output'];
  points?: Maybe<Scalars['Int']['output']>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  scoringMode: MapPinScoringMode;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  zeroPointsRadius?: Maybe<Scalars['Int']['output']>;
};

/** Scored by points, not graded. The correct position or area is on the question. */
export type MapPinQuestionResults = QuizQuestionResults & {
  __typename?: 'MapPinQuestionResults';
  /** POINT_RADIUS only. */
  averageDistance?: Maybe<Scalars['Float']['output']>;
  averagePoints?: Maybe<Scalars['Float']['output']>;
  fullPointsCount: Scalars['Int']['output'];
  /** In the order last answered. */
  pins: Array<MapPinResult>;
  question: QuizQuestion;
  responseCount: Scalars['Int']['output'];
};

export type MapPinResponse = QuizResponse & {
  __typename?: 'MapPinResponse';
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  distance?: Maybe<Scalars['Float']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  submittedPosition: MapPoint;
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type MapPinResult = {
  __typename?: 'MapPinResult';
  /** Pixels from the correct position. POINT_RADIUS only. */
  distance?: Maybe<Scalars['Float']['output']>;
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  position: MapPoint;
};

export enum MapPinScoringMode {
  PointRadius = 'POINT_RADIUS',
  Polygon = 'POLYGON'
}

export type MapPoint = {
  __typename?: 'MapPoint';
  x: Scalars['Int']['output'];
  y: Scalars['Int']['output'];
};

export type MapPointInput = {
  x: Scalars['Int']['input'];
  y: Scalars['Int']['input'];
};

export type MarkdownText = {
  __typename?: 'MarkdownText';
  html: Scalars['String']['output'];
  markdown: Scalars['String']['output'];
};

export type MissingContentProgressPreview = {
  __typename?: 'MissingContentProgressPreview';
  affectedUsers: Array<MissingContentProgressUser>;
  totalEvents: Scalars['Int']['output'];
  totalUsers: Scalars['Int']['output'];
};

export type MissingContentProgressUser = {
  __typename?: 'MissingContentProgressUser';
  eventCount: Scalars['Int']['output'];
  user: User;
};

export type MissingScoreJournalPreview = {
  __typename?: 'MissingScoreJournalPreview';
  affectedUsers: Array<MissingScoreJournalUser>;
  totalEvents: Scalars['Int']['output'];
  totalUsers: Scalars['Int']['output'];
};

export type MissingScoreJournalUser = {
  __typename?: 'MissingScoreJournalUser';
  eventCount: Scalars['Int']['output'];
  user: User;
};

export type MissingStreakProgressPreview = {
  __typename?: 'MissingStreakProgressPreview';
  affectedUsers: Array<MissingStreakProgressUser>;
  totalEvents: Scalars['Int']['output'];
  totalUsers: Scalars['Int']['output'];
};

export type MissingStreakProgressUser = {
  __typename?: 'MissingStreakProgressUser';
  eventCount: Scalars['Int']['output'];
  user: User;
};

export type Mutation = {
  __typename?: 'Mutation';
  _empty?: Maybe<Scalars['Boolean']['output']>;
  acceptConsent: UserConsent;
  addQuizQuestion: QuizQuestion;
  addTeamMembers: Team;
  /**
   * Adds every matching user who is not in the project yet. One-time: users who
   * are created or reach the age later are not added.
   */
  addUsersToProjectAsync: BulkJob;
  adminSetUserConsent: UserConsentHistoryEntry;
  archiveConsent: Consent;
  archiveProject: Scalars['Boolean']['output'];
  assignChallengeToEvent: Challenge;
  assignRole: UserRole;
  assignTeamLead: Team;
  assignTeamsToSuperTeam: SuperTeam;
  assignUserToEvent: User;
  assignUserToProject: User;
  asyncBulkScoreAdjustment: BulkJob;
  asyncBulkScoreAdjustmentByTarget: BulkJob;
  awardAchievement: Achievement;
  awardSuperTeamAchievement: Achievement;
  bulkAwardAchievements: Array<Achievement>;
  bulkAwardAchievementsAsync: BulkJob;
  bulkCompleteChallenges: Array<Challenge>;
  bulkCompleteChallengesAsync: BulkJob;
  bulkEnrollUsersInChallenge: Array<Challenge>;
  bulkEnrollUsersInChallengeAsync: BulkJob;
  bulkPublishChallenges: Array<Challenge>;
  bulkPublishChallengesAsync: BulkJob;
  bulkUnenrollUsersFromChallenge: Scalars['Boolean']['output'];
  bulkUnenrollUsersFromChallengeAsync: BulkJob;
  clearAllCache: Scalars['Boolean']['output'];
  completeChallenge: Challenge;
  createChallenge: Challenge;
  createConsent: Consent;
  createContentAchievement: ContentAchievement;
  createContentAchievementFromExternalContent: ContentAchievement;
  createEvent: Event;
  createExternalLink: ExternalLink;
  createLeaderboardConfig: LeaderboardConfig;
  createProject: Project;
  createQuiz: Quiz;
  createQuizAchievement: QuizAchievement;
  createQuizCountAchievement: QuizCountAchievement;
  createQuizSession: QuizSession;
  createQuizSubmission: QuizSubmission;
  createScoreAdjustment: ScoreJournal;
  createSimpleAchievement: SimpleAchievement;
  createStreakAchievement: StreakAchievement;
  createSuperTeam: SuperTeam;
  createTeam: Team;
  createTeamScoreAdjustment: Array<ScoreJournal>;
  createWebhook: Webhook;
  deleteAchievement: Scalars['Boolean']['output'];
  deleteChallenge: Scalars['Boolean']['output'];
  deleteEvent: Scalars['Boolean']['output'];
  deleteExternalLink: Scalars['Boolean']['output'];
  deleteFeedback: Scalars['Boolean']['output'];
  deleteLeaderboardConfig: Scalars['Boolean']['output'];
  deleteProject: Scalars['Boolean']['output'];
  deleteQuiz: Scalars['Boolean']['output'];
  deleteQuizQuestion: Scalars['Boolean']['output'];
  deleteQuizSession: Scalars['Boolean']['output'];
  deleteScoreJournalEntry: Scalars['Boolean']['output'];
  deleteSuperTeam: Scalars['Boolean']['output'];
  deleteTeam: Scalars['Boolean']['output'];
  deleteWebhook: Scalars['Boolean']['output'];
  enrollInChallenge: Challenge;
  enrollUserInChallenge: Challenge;
  finalizeQuiz: QuizSubmission;
  finishQuizSession: QuizSession;
  fixMissingContentProgressAsync: Array<BulkJob>;
  fixMissingStreakProgressAsync: Array<BulkJob>;
  forwardFeedbackToDesk: Scalars['Boolean']['output'];
  gdprEraseUser: GdprErasureResult;
  grantQuizSessionAccess: Scalars['Int']['output'];
  grantQuizSessionAccessAsync: BulkJob;
  joinEvent: Event;
  joinProject: Project;
  joinTeam: Team;
  linkAchievementToChallenge: Achievement;
  lockQuizSession: QuizSession;
  lockUserChurch: User;
  markAchievementCelebrated: Scalars['Boolean']['output'];
  markContentItemCompleted: Array<ContentAchievement>;
  markFeedbackHandled: UserFeedback;
  markStreakItemCompleted: Array<StreakAchievement>;
  moveEvent: Event;
  openQuizSession: QuizSession;
  publishChallenge: Challenge;
  recalculateContentAchievements: RecalculateResult;
  recalculateQuizCountAchievements: RecalculateResult;
  recalculateStreakAchievements: RecalculateResult;
  recordBetResult: QuizResponse;
  recordBetResults: Array<QuizResponse>;
  regenerateJoinCode: Team;
  registerPushSubscription: PushSubscription;
  rejectConsent: UserConsent;
  removeTeamMembers: Team;
  removeUserFromProject: User;
  reopenQuizSession: QuizSession;
  reorderAchievements: Array<Achievement>;
  reorderExternalLinks: Array<ExternalLink>;
  reorderQuizQuestions: Array<QuizQuestion>;
  resetQuizSessionSubmission: Scalars['Boolean']['output'];
  retryBulkJob: BulkJob;
  revokeAchievement: Scalars['Boolean']['output'];
  revokeAllQuizSessionAccess: Scalars['Boolean']['output'];
  revokeQuizSessionAccess: Scalars['Boolean']['output'];
  revokeRole: Scalars['Boolean']['output'];
  revokeSuperTeamAchievement: Scalars['Boolean']['output'];
  revokeTeamAchievement: Scalars['Boolean']['output'];
  selfCompleteChallenge: SimpleChallenge;
  sendPushNotification: SendPushNotificationResult;
  setChallengeRequirements: Challenge;
  setChallengeVisibility: Challenge;
  /** Changes the project every end user sees. Validates that the project exists. */
  setCurrentProject: Project;
  setNotificationPreference: PushNotificationPreference;
  /**
   * Writes existing settings keys in one transaction. Every value is validated
   * before any of them is written, so a bad value leaves nothing changed. New
   * keys cannot be invented here.
   */
  setSettings: Array<Setting>;
  startQuizSession: QuizSubmission;
  submitFeedback: UserFeedback;
  submitQuizAnswer: QuizResponse;
  syncUser: SyncUserResult;
  testWebhook: WebhookLog;
  unarchiveConsent: Consent;
  uncompleteChallenge: Scalars['Boolean']['output'];
  unenrollFromChallenge: Scalars['Boolean']['output'];
  unenrollUserFromChallenge: Scalars['Boolean']['output'];
  unlockUserChurch: User;
  unmarkContentItemCompleted: Array<ContentAchievement>;
  unmarkStreakItemCompleted: Array<StreakAchievement>;
  unregisterPushSubscription: Scalars['Boolean']['output'];
  updateAchievement: Achievement;
  updateAvatar: User;
  updateChallenge: Challenge;
  updateChurch: Church;
  updateConsent: Consent;
  updateContentAchievement: ContentAchievement;
  updateEvent: Event;
  updateExternalLink: ExternalLink;
  updateFeedbackTags: UserFeedback;
  updateLeaderboardConfig: LeaderboardConfig;
  updateProject: Project;
  updateQuiz: Quiz;
  updateQuizAchievement: QuizAchievement;
  updateQuizAnswer: QuizResponse;
  updateQuizCountAchievement: QuizCountAchievement;
  updateQuizQuestion: QuizQuestion;
  updateQuizSession: QuizSession;
  updateStreakAchievement: StreakAchievement;
  updateSuperTeam: SuperTeam;
  updateTeam: Team;
  updateWebhook: Webhook;
};


export type MutationAcceptConsentArgs = {
  consentId: Scalars['ID']['input'];
};


export type MutationAddQuizQuestionArgs = {
  input: CreateQuizQuestionInput;
  quizId: Scalars['ID']['input'];
};


export type MutationAddTeamMembersArgs = {
  force?: InputMaybe<Scalars['Boolean']['input']>;
  teamId: Scalars['ID']['input'];
  userIds: Array<Scalars['ID']['input']>;
};


export type MutationAddUsersToProjectAsyncArgs = {
  projectId: Scalars['ID']['input'];
  target: AddUsersToProjectTargetInput;
};


export type MutationAdminSetUserConsentArgs = {
  action: ConsentAction;
  consentId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationArchiveConsentArgs = {
  id: Scalars['ID']['input'];
};


export type MutationArchiveProjectArgs = {
  id: Scalars['ID']['input'];
};


export type MutationAssignChallengeToEventArgs = {
  challengeId: Scalars['ID']['input'];
  eventId: Scalars['ID']['input'];
};


export type MutationAssignRoleArgs = {
  input: AssignRoleInput;
};


export type MutationAssignTeamLeadArgs = {
  teamId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationAssignTeamsToSuperTeamArgs = {
  superTeamId: Scalars['ID']['input'];
  teamIds: Array<Scalars['ID']['input']>;
};


export type MutationAssignUserToEventArgs = {
  eventId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationAssignUserToProjectArgs = {
  projectId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationAsyncBulkScoreAdjustmentArgs = {
  input: AsyncBulkScoreAdjustmentInput;
};


export type MutationAsyncBulkScoreAdjustmentByTargetArgs = {
  input: AsyncBulkScoreAdjustmentByTargetInput;
};


export type MutationAwardAchievementArgs = {
  achievementId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  userId: Scalars['ID']['input'];
};


export type MutationAwardSuperTeamAchievementArgs = {
  achievementId: Scalars['ID']['input'];
  superTeamId: Scalars['ID']['input'];
};


export type MutationBulkAwardAchievementsArgs = {
  achievementId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  teamId?: InputMaybe<Scalars['ID']['input']>;
  userIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};


export type MutationBulkAwardAchievementsAsyncArgs = {
  achievementId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  teamId?: InputMaybe<Scalars['ID']['input']>;
  userIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};


export type MutationBulkCompleteChallengesArgs = {
  challengeId: Scalars['ID']['input'];
  completedAt?: InputMaybe<Scalars['DateTime']['input']>;
  target: EnrollmentTargetInput;
};


export type MutationBulkCompleteChallengesAsyncArgs = {
  challengeId: Scalars['ID']['input'];
  completedAt?: InputMaybe<Scalars['DateTime']['input']>;
  target: EnrollmentTargetInput;
};


export type MutationBulkEnrollUsersInChallengeArgs = {
  challengeId: Scalars['ID']['input'];
  target: EnrollmentTargetInput;
};


export type MutationBulkEnrollUsersInChallengeAsyncArgs = {
  challengeId: Scalars['ID']['input'];
  target: EnrollmentTargetInput;
};


export type MutationBulkPublishChallengesArgs = {
  ids: Array<Scalars['ID']['input']>;
  publishedAt: Scalars['DateTime']['input'];
};


export type MutationBulkPublishChallengesAsyncArgs = {
  ids: Array<Scalars['ID']['input']>;
  publishedAt: Scalars['DateTime']['input'];
};


export type MutationBulkUnenrollUsersFromChallengeArgs = {
  challengeId: Scalars['ID']['input'];
  target: EnrollmentTargetInput;
};


export type MutationBulkUnenrollUsersFromChallengeAsyncArgs = {
  challengeId: Scalars['ID']['input'];
  target: EnrollmentTargetInput;
};


export type MutationCompleteChallengeArgs = {
  challengeId: Scalars['ID']['input'];
  completedAt?: InputMaybe<Scalars['DateTime']['input']>;
  userId: Scalars['ID']['input'];
};


export type MutationCreateChallengeArgs = {
  eventId?: InputMaybe<Scalars['ID']['input']>;
  input: CreateChallengeInput;
  projectId: Scalars['ID']['input'];
};


export type MutationCreateConsentArgs = {
  body: Scalars['String']['input'];
  isRemote?: InputMaybe<Scalars['Boolean']['input']>;
  isRequired?: InputMaybe<Scalars['Boolean']['input']>;
  key: Scalars['String']['input'];
  managedBy?: InputMaybe<Scalars['String']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  publishedAt?: InputMaybe<Scalars['DateTime']['input']>;
  shortText?: InputMaybe<Scalars['String']['input']>;
  title: Scalars['String']['input'];
  url?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateContentAchievementArgs = {
  input: CreateContentAchievementInput;
};


export type MutationCreateContentAchievementFromExternalContentArgs = {
  input: CreateContentAchievementFromExternalContentInput;
};


export type MutationCreateEventArgs = {
  input: CreateEventInput;
  projectId: Scalars['ID']['input'];
};


export type MutationCreateExternalLinkArgs = {
  input: CreateExternalLinkInput;
};


export type MutationCreateLeaderboardConfigArgs = {
  input: CreateLeaderboardConfigInput;
};


export type MutationCreateProjectArgs = {
  input: CreateProjectInput;
};


export type MutationCreateQuizArgs = {
  input: CreateQuizInput;
};


export type MutationCreateQuizAchievementArgs = {
  input: CreateQuizAchievementInput;
};


export type MutationCreateQuizCountAchievementArgs = {
  input: CreateQuizCountAchievementInput;
};


export type MutationCreateQuizSessionArgs = {
  input: CreateQuizSessionInput;
};


export type MutationCreateQuizSubmissionArgs = {
  completedAt?: InputMaybe<Scalars['DateTime']['input']>;
  quizId: Scalars['ID']['input'];
  responses: Array<SubmitQuizAnswerInput>;
  userId: Scalars['ID']['input'];
};


export type MutationCreateScoreAdjustmentArgs = {
  input: CreateScoreAdjustmentInput;
};


export type MutationCreateSimpleAchievementArgs = {
  input: CreateSimpleAchievementInput;
};


export type MutationCreateStreakAchievementArgs = {
  input: CreateStreakAchievementInput;
};


export type MutationCreateSuperTeamArgs = {
  input: CreateSuperTeamInput;
  projectId: Scalars['ID']['input'];
};


export type MutationCreateTeamArgs = {
  input: CreateTeamInput;
  projectId: Scalars['ID']['input'];
};


export type MutationCreateTeamScoreAdjustmentArgs = {
  input: CreateTeamScoreAdjustmentInput;
};


export type MutationCreateWebhookArgs = {
  input: CreateWebhookInput;
};


export type MutationDeleteAchievementArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteChallengeArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteEventArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteExternalLinkArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteFeedbackArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteLeaderboardConfigArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteProjectArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteQuizArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteQuizQuestionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteQuizSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteScoreJournalEntryArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteSuperTeamArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteTeamArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteWebhookArgs = {
  id: Scalars['ID']['input'];
};


export type MutationEnrollInChallengeArgs = {
  challengeId: Scalars['ID']['input'];
};


export type MutationEnrollUserInChallengeArgs = {
  challengeId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationFinalizeQuizArgs = {
  submissionId: Scalars['ID']['input'];
};


export type MutationFinishQuizSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationForwardFeedbackToDeskArgs = {
  destination: ForwardDestination;
  feedbackId: Scalars['ID']['input'];
};


export type MutationGdprEraseUserArgs = {
  input: GdprEraseUserInput;
};


export type MutationGrantQuizSessionAccessArgs = {
  input: GrantQuizSessionAccessInput;
};


export type MutationGrantQuizSessionAccessAsyncArgs = {
  input: GrantQuizSessionAccessInput;
};


export type MutationJoinEventArgs = {
  eventId: Scalars['ID']['input'];
};


export type MutationJoinProjectArgs = {
  projectId: Scalars['ID']['input'];
};


export type MutationJoinTeamArgs = {
  code: Scalars['ID']['input'];
};


export type MutationLinkAchievementToChallengeArgs = {
  achievementId: Scalars['ID']['input'];
  challengeId: Scalars['ID']['input'];
};


export type MutationLockQuizSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationLockUserChurchArgs = {
  userId: Scalars['ID']['input'];
};


export type MutationMarkAchievementCelebratedArgs = {
  achievementId: Scalars['ID']['input'];
};


export type MutationMarkContentItemCompletedArgs = {
  externalContentId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationMarkFeedbackHandledArgs = {
  feedbackId: Scalars['ID']['input'];
};


export type MutationMarkStreakItemCompletedArgs = {
  externalContentId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  userId: Scalars['ID']['input'];
};


export type MutationMoveEventArgs = {
  id: Scalars['ID']['input'];
  newProjectId: Scalars['ID']['input'];
};


export type MutationOpenQuizSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationPublishChallengeArgs = {
  id: Scalars['ID']['input'];
  publishedAt: Scalars['DateTime']['input'];
};


export type MutationRecalculateContentAchievementsArgs = {
  achievementId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  projectId: Scalars['ID']['input'];
};


export type MutationRecalculateQuizCountAchievementsArgs = {
  achievementId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  projectId: Scalars['ID']['input'];
};


export type MutationRecalculateStreakAchievementsArgs = {
  achievementId: Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
  projectId: Scalars['ID']['input'];
};


export type MutationRecordBetResultArgs = {
  input: RecordBetResultInput;
};


export type MutationRecordBetResultsArgs = {
  inputs: Array<RecordBetResultInput>;
};


export type MutationRegenerateJoinCodeArgs = {
  teamId: Scalars['ID']['input'];
};


export type MutationRegisterPushSubscriptionArgs = {
  input: RegisterPushSubscriptionInput;
};


export type MutationRejectConsentArgs = {
  consentId: Scalars['ID']['input'];
};


export type MutationRemoveTeamMembersArgs = {
  teamId: Scalars['ID']['input'];
  userIds: Array<Scalars['ID']['input']>;
};


export type MutationRemoveUserFromProjectArgs = {
  projectId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationReopenQuizSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationReorderAchievementsArgs = {
  achievementIds: Array<Scalars['ID']['input']>;
  projectId: Scalars['ID']['input'];
};


export type MutationReorderExternalLinksArgs = {
  linkIds: Array<Scalars['ID']['input']>;
  projectId: Scalars['ID']['input'];
};


export type MutationReorderQuizQuestionsArgs = {
  questionIds: Array<Scalars['ID']['input']>;
  quizId: Scalars['ID']['input'];
};


export type MutationResetQuizSessionSubmissionArgs = {
  sessionId: Scalars['ID']['input'];
};


export type MutationRetryBulkJobArgs = {
  id: Scalars['ID']['input'];
};


export type MutationRevokeAchievementArgs = {
  achievementId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationRevokeAllQuizSessionAccessArgs = {
  sessionId: Scalars['ID']['input'];
};


export type MutationRevokeQuizSessionAccessArgs = {
  sessionId: Scalars['ID']['input'];
  userIds: Array<Scalars['ID']['input']>;
};


export type MutationRevokeRoleArgs = {
  input: RevokeRoleInput;
};


export type MutationRevokeSuperTeamAchievementArgs = {
  achievementId: Scalars['ID']['input'];
  superTeamId: Scalars['ID']['input'];
};


export type MutationRevokeTeamAchievementArgs = {
  achievementId: Scalars['ID']['input'];
  teamId: Scalars['ID']['input'];
};


export type MutationSelfCompleteChallengeArgs = {
  challengeId: Scalars['ID']['input'];
};


export type MutationSendPushNotificationArgs = {
  input: SendPushNotificationInput;
};


export type MutationSetChallengeRequirementsArgs = {
  id: Scalars['ID']['input'];
  requiresSuperTeamMembership?: InputMaybe<Scalars['Boolean']['input']>;
  requiresTeamMembership?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationSetChallengeVisibilityArgs = {
  id: Scalars['ID']['input'];
  startedAt?: InputMaybe<Scalars['DateTime']['input']>;
  visibleAt: Scalars['DateTime']['input'];
};


export type MutationSetCurrentProjectArgs = {
  projectId: Scalars['ID']['input'];
};


export type MutationSetNotificationPreferenceArgs = {
  input: SetNotificationPreferenceInput;
};


export type MutationSetSettingsArgs = {
  input: Array<SettingInput>;
};


export type MutationStartQuizSessionArgs = {
  sessionId: Scalars['ID']['input'];
};


export type MutationSubmitFeedbackArgs = {
  input: SubmitFeedbackInput;
};


export type MutationSubmitQuizAnswerArgs = {
  input: SubmitQuizAnswerInput;
  submissionId: Scalars['ID']['input'];
};


export type MutationSyncUserArgs = {
  userId: Scalars['ID']['input'];
};


export type MutationTestWebhookArgs = {
  id: Scalars['ID']['input'];
};


export type MutationUnarchiveConsentArgs = {
  id: Scalars['ID']['input'];
};


export type MutationUncompleteChallengeArgs = {
  challengeId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationUnenrollFromChallengeArgs = {
  challengeId: Scalars['ID']['input'];
};


export type MutationUnenrollUserFromChallengeArgs = {
  challengeId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationUnlockUserChurchArgs = {
  userId: Scalars['ID']['input'];
};


export type MutationUnmarkContentItemCompletedArgs = {
  externalContentId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationUnmarkStreakItemCompletedArgs = {
  externalContentId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationUnregisterPushSubscriptionArgs = {
  endpoint: Scalars['String']['input'];
};


export type MutationUpdateAchievementArgs = {
  id: Scalars['ID']['input'];
  input: UpdateAchievementInput;
};


export type MutationUpdateAvatarArgs = {
  file: Scalars['Upload']['input'];
};


export type MutationUpdateChallengeArgs = {
  id: Scalars['ID']['input'];
  input: UpdateChallengeInput;
};


export type MutationUpdateChurchArgs = {
  id: Scalars['ID']['input'];
  input: UpdateChurchInput;
};


export type MutationUpdateConsentArgs = {
  body?: InputMaybe<Scalars['String']['input']>;
  id: Scalars['ID']['input'];
  isRequired?: InputMaybe<Scalars['Boolean']['input']>;
  managedBy?: InputMaybe<Scalars['String']['input']>;
  publishedAt?: InputMaybe<Scalars['DateTime']['input']>;
  shortText?: InputMaybe<Scalars['String']['input']>;
  title?: InputMaybe<Scalars['String']['input']>;
  url?: InputMaybe<Scalars['String']['input']>;
};


export type MutationUpdateContentAchievementArgs = {
  id: Scalars['ID']['input'];
  input: UpdateContentAchievementInput;
};


export type MutationUpdateEventArgs = {
  id: Scalars['ID']['input'];
  input: UpdateEventInput;
};


export type MutationUpdateExternalLinkArgs = {
  id: Scalars['ID']['input'];
  input: UpdateExternalLinkInput;
};


export type MutationUpdateFeedbackTagsArgs = {
  feedbackId: Scalars['ID']['input'];
  tags: Array<Scalars['String']['input']>;
};


export type MutationUpdateLeaderboardConfigArgs = {
  id: Scalars['ID']['input'];
  input: UpdateLeaderboardConfigInput;
};


export type MutationUpdateProjectArgs = {
  id: Scalars['ID']['input'];
  input: UpdateProjectInput;
};


export type MutationUpdateQuizArgs = {
  id: Scalars['ID']['input'];
  input: UpdateQuizInput;
};


export type MutationUpdateQuizAchievementArgs = {
  id: Scalars['ID']['input'];
  input: UpdateQuizAchievementInput;
};


export type MutationUpdateQuizAnswerArgs = {
  input: UpdateQuizAnswerInput;
  responseId: Scalars['ID']['input'];
};


export type MutationUpdateQuizCountAchievementArgs = {
  id: Scalars['ID']['input'];
  input: UpdateQuizCountAchievementInput;
};


export type MutationUpdateQuizQuestionArgs = {
  id: Scalars['ID']['input'];
  input: UpdateQuizQuestionInput;
};


export type MutationUpdateQuizSessionArgs = {
  id: Scalars['ID']['input'];
  input: UpdateQuizSessionInput;
};


export type MutationUpdateStreakAchievementArgs = {
  id: Scalars['ID']['input'];
  input: UpdateStreakAchievementInput;
};


export type MutationUpdateSuperTeamArgs = {
  id: Scalars['ID']['input'];
  input: UpdateSuperTeamInput;
};


export type MutationUpdateTeamArgs = {
  id: Scalars['ID']['input'];
  input: UpdateTeamInput;
};


export type MutationUpdateWebhookArgs = {
  id: Scalars['ID']['input'];
  input: UpdateWebhookInput;
};

export enum NotificationType {
  AchievementUnlocked = 'ACHIEVEMENT_UNLOCKED',
  ChallengeAvailable = 'CHALLENGE_AVAILABLE',
  Generic = 'GENERIC'
}

export type NumberBucket = {
  __typename?: 'NumberBucket';
  count: Scalars['Int']['output'];
  from: Scalars['Float']['output'];
  percentage: Scalars['Float']['output'];
  to: Scalars['Float']['output'];
};

export type NumberQuestion = QuizQuestion & {
  __typename?: 'NumberQuestion';
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  maxValue?: Maybe<Scalars['Float']['output']>;
  minValue?: Maybe<Scalars['Float']['output']>;
  points?: Maybe<Scalars['Int']['output']>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  stepValue?: Maybe<Scalars['Float']['output']>;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
};

/** NUMBER stores no correct answer, so results describe the distribution. */
export type NumberQuestionResults = QuizQuestionResults & {
  __typename?: 'NumberQuestionResults';
  average?: Maybe<Scalars['Float']['output']>;
  buckets: Array<NumberBucket>;
  max?: Maybe<Scalars['Float']['output']>;
  median?: Maybe<Scalars['Float']['output']>;
  min?: Maybe<Scalars['Float']['output']>;
  question: QuizQuestion;
  responseCount: Scalars['Int']['output'];
};

export type NumberResponse = QuizResponse & {
  __typename?: 'NumberResponse';
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  numberResponse: Scalars['Float']['output'];
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type OrderingItemResult = {
  __typename?: 'OrderingItemResult';
  correctPosition: Scalars['Int']['output'];
  correctlyPlacedCount: Scalars['Int']['output'];
  item: QuizOrderingItem;
  percentage: Scalars['Float']['output'];
};

export type OrderingQuestion = QuizQuestion & {
  __typename?: 'OrderingQuestion';
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  orderingItems: Array<QuizOrderingItem>;
  points?: Maybe<Scalars['Int']['output']>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
};

/**
 * Graded all-or-nothing, so per-position accuracy is what shows where people
 * went wrong.
 */
export type OrderingQuestionResults = QuizQuestionResults & {
  __typename?: 'OrderingQuestionResults';
  fullyCorrectCount: Scalars['Int']['output'];
  items: Array<OrderingItemResult>;
  question: QuizQuestion;
  responseCount: Scalars['Int']['output'];
};

export type OrderingResponse = QuizResponse & {
  __typename?: 'OrderingResponse';
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  submittedOrder: Array<Scalars['ID']['output']>;
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type PageInfo = {
  __typename?: 'PageInfo';
  endCursor?: Maybe<Scalars['String']['output']>;
  hasNextPage: Scalars['Boolean']['output'];
  hasPreviousPage: Scalars['Boolean']['output'];
  startCursor?: Maybe<Scalars['String']['output']>;
};

export type PluginChallenge = Challenge & {
  __typename?: 'PluginChallenge';
  buttonText?: Maybe<Scalars['String']['output']>;
  completionCount: Scalars['Int']['output'];
  description: Scalars['HTML']['output'];
  endTime?: Maybe<Scalars['DateTime']['output']>;
  event?: Maybe<Event>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  pluginChallengeId: Scalars['String']['output'];
  project: Project;
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  requiresSuperTeamMembership: Scalars['Boolean']['output'];
  requiresTeamMembership: Scalars['Boolean']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  userCompletedAt?: Maybe<Scalars['DateTime']['output']>;
  userEnrolledAt?: Maybe<Scalars['DateTime']['output']>;
  visibleAt?: Maybe<Scalars['DateTime']['output']>;
};

export type PredefinedOptionResult = {
  __typename?: 'PredefinedOptionResult';
  answer: QuizPredefinedAnswer;
  count: Scalars['Int']['output'];
  isCorrect: Scalars['Boolean']['output'];
  percentage: Scalars['Float']['output'];
};

export type PredefinedQuestion = QuizQuestion & {
  __typename?: 'PredefinedQuestion';
  allowMultipleSelection: Scalars['Boolean']['output'];
  answerLabelStyle: QuizAnswerLabelStyle;
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  points?: Maybe<Scalars['Int']['output']>;
  predefinedAnswers: Array<QuizPredefinedAnswer>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
};

export type PredefinedQuestionResults = QuizQuestionResults & {
  __typename?: 'PredefinedQuestionResults';
  /** Responses that selected exactly the correct set of answers. */
  correctCount: Scalars['Int']['output'];
  options: Array<PredefinedOptionResult>;
  question: QuizQuestion;
  responseCount: Scalars['Int']['output'];
};

export type PredefinedResponse = QuizResponse & {
  __typename?: 'PredefinedResponse';
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  selectedAnswerIds: Array<Scalars['ID']['output']>;
  selectedAnswers: Array<QuizPredefinedAnswer>;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type Project = {
  __typename?: 'Project';
  achievements: Array<Achievement>;
  activeChallenges: Array<Challenge>;
  activeChallengesCount: Scalars['Int']['output'];
  /**
   * Daily activity for the last `days` days, oldest first, for trend display.
   * Every day in the window is present, including days with no activity, so the
   * result can be plotted directly without gap-filling on the client.
   */
  activityTrend: Array<ProjectActivityPoint>;
  archivedAt?: Maybe<Scalars['Boolean']['output']>;
  branding: Branding;
  challenges: Array<Challenge>;
  completedChallenges: Array<Challenge>;
  description: Scalars['String']['output'];
  endDate: Scalars['DateTime']['output'];
  events: Array<Event>;
  externalLinks: Array<ExternalLink>;
  id: Scalars['ID']['output'];
  infoMessage?: Maybe<MarkdownText>;
  infoMessageEnd?: Maybe<Scalars['DateTime']['output']>;
  infoMessageStart?: Maybe<Scalars['DateTime']['output']>;
  journal: ScoreJournalConnection;
  /**
   * Ad-hoc leaderboard computed directly from the given entityType/filter at request time.
   * For named, admin-curated leaderboards, see `leaderboards` (LeaderboardConfig) instead.
   */
  leaderboard: LeaderboardConnection;
  /** Active leaderboard configs for this project (all configs, including inactive, for admins/superadmins). */
  leaderboards: Array<LeaderboardConfig>;
  myChurchTeams: Array<Team>;
  myPoints: Scalars['Int']['output'];
  myTeam?: Maybe<Team>;
  name: Scalars['String']['output'];
  rules?: Maybe<MarkdownText>;
  startDate: Scalars['DateTime']['output'];
  teams: Array<Team>;
  translationStatus: Array<TranslationFieldStatus>;
};


export type ProjectActivityTrendArgs = {
  days?: InputMaybe<Scalars['Int']['input']>;
};


export type ProjectJournalArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<ScoreJournalFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type ProjectLeaderboardArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  entityType: LeaderboardEntityType;
  filter?: InputMaybe<LeaderboardFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};

/**
 * One day of aggregate activity in a project, derived from the score journal —
 * which covers every point award regardless of source, so it reflects challenge
 * completions, achievements, quizzes and manual adjustments alike.
 */
export type ProjectActivityPoint = {
  __typename?: 'ProjectActivityPoint';
  /** Distinct users who were awarded points that day. */
  activeUsers: Scalars['Int']['output'];
  date: Scalars['Date']['output'];
  /** Points awarded that day. */
  points: Scalars['Int']['output'];
};

export type ProjectConnection = {
  __typename?: 'ProjectConnection';
  edges: Array<ProjectEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ProjectEdge = {
  __typename?: 'ProjectEdge';
  cursor: Scalars['String']['output'];
  node: Project;
};

export type ProjectFilter = {
  archived?: InputMaybe<Scalars['Boolean']['input']>;
  endDateAfter?: InputMaybe<Scalars['DateTime']['input']>;
  endDateBefore?: InputMaybe<Scalars['DateTime']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  startDateAfter?: InputMaybe<Scalars['DateTime']['input']>;
  startDateBefore?: InputMaybe<Scalars['DateTime']['input']>;
};

export type PushNotificationPreference = {
  __typename?: 'PushNotificationPreference';
  enabled: Scalars['Boolean']['output'];
  notificationType: NotificationType;
  updatedAt: Scalars['DateTime']['output'];
};

export type PushSubscription = {
  __typename?: 'PushSubscription';
  createdAt: Scalars['DateTime']['output'];
  id: Scalars['ID']['output'];
};

export type Query = {
  __typename?: 'Query';
  achievement: Achievement;
  achievements: AchievementConnection;
  adminCheckAchievementProgress: AdminAchievementProgress;
  adminConsents: Array<Consent>;
  adminDashboardStats: AdminDashboardStats;
  adminExternalContentEvents: Array<AdminExternalContentEvent>;
  adminScoreJournal: ScoreJournalConnection;
  bulkJob?: Maybe<BulkJob>;
  bulkJobs: BulkJobConnection;
  challenge: Challenge;
  challenges: ChallengeConnection;
  church: Church;
  churchAdminStatistics: ChurchAdminStatistics;
  churches: ChurchConnection;
  consent: Consent;
  consents: Array<Consent>;
  currentEvent: Event;
  currentProject: Project;
  currentTime: Scalars['DateTime']['output'];
  event: Event;
  events: EventConnection;
  externalContent: ExternalContent;
  externalContents: ExternalContentConnection;
  feedback: FeedbackConnection;
  feedbackPlatforms: Array<Scalars['String']['output']>;
  feedbackTags: Array<Scalars['String']['output']>;
  fileUpload?: Maybe<FileUpload>;
  firebaseToken: FirebaseTokenResponse;
  frontendConfig: Scalars['JSON']['output'];
  /** Superadmin only (enforced in resolver). */
  gdprErasurePreview: GdprErasurePreview;
  instanceID: Scalars['String']['output'];
  leaderboardConfig: LeaderboardConfig;
  leaderboardConfigs: LeaderboardConfigConnection;
  me: User;
  myBulkJobs: Array<BulkJob>;
  myCurrentEvent: Event;
  myCurrentProject: Project;
  myEvents: Array<Event>;
  myProjects: Array<Project>;
  myPushNotificationPreferences: Array<PushNotificationPreference>;
  pendingConsents: Array<Consent>;
  previewMissingContentProgress: MissingContentProgressPreview;
  previewMissingScoreJournal: MissingScoreJournalPreview;
  previewMissingStreakProgress: MissingStreakProgressPreview;
  project: Project;
  projects: ProjectConnection;
  pushNotificationsEnabled: Scalars['Boolean']['output'];
  quiz: Quiz;
  quizResults: QuizResults;
  quizSession?: Maybe<QuizSession>;
  quizSessions: Array<QuizSession>;
  quizSubmission: QuizSubmission;
  quizSubmissions: QuizSubmissionConnection;
  quizzes: QuizConnection;
  scoreJournal: ScoreJournalConnection;
  /** Superadmin only — enforced in the resolver, not by @requireRole. */
  settings: Array<Setting>;
  superteam: SuperTeam;
  superteams: SuperTeamConnection;
  team: Team;
  teamByJoinCode?: Maybe<Team>;
  teams: TeamConnection;
  user: User;
  userRoles: Array<UserRole>;
  users: UserConnection;
  /**
   * How many users `addUsersToProjectAsync` would add for this target. Users
   * already in the project are not counted. Admins and superadmins only.
   */
  usersToAddToProjectCount: Scalars['Int']['output'];
  usersWithRole: Array<User>;
  vapidPublicKey: Scalars['String']['output'];
  webhook?: Maybe<Webhook>;
  webhooks: Array<Webhook>;
};


export type QueryAchievementArgs = {
  id: Scalars['ID']['input'];
};


export type QueryAchievementsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter: AchievementFilter;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryAdminCheckAchievementProgressArgs = {
  achievementId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type QueryAdminConsentsArgs = {
  includeArchived?: InputMaybe<Scalars['Boolean']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryAdminExternalContentEventsArgs = {
  externalContentId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type QueryAdminScoreJournalArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<ScoreJournalFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryBulkJobArgs = {
  id: Scalars['ID']['input'];
};


export type QueryBulkJobsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<BulkJobFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryChallengeArgs = {
  id: Scalars['ID']['input'];
};


export type QueryChallengesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<ChallengeFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryChurchArgs = {
  id: Scalars['ID']['input'];
};


export type QueryChurchesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<ChurchFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryConsentArgs = {
  id: Scalars['ID']['input'];
};


export type QueryEventArgs = {
  id: Scalars['ID']['input'];
};


export type QueryEventsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<EventFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryExternalContentArgs = {
  id: Scalars['ID']['input'];
};


export type QueryExternalContentsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter: ExternalContentFilter;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  sortBy?: InputMaybe<ExternalContentSortBy>;
};


export type QueryFeedbackArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<FeedbackFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryFileUploadArgs = {
  id: Scalars['ID']['input'];
};


export type QueryGdprErasurePreviewArgs = {
  target: GdprErasureTarget;
};


export type QueryLeaderboardConfigArgs = {
  id: Scalars['ID']['input'];
};


export type QueryLeaderboardConfigsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<LeaderboardConfigFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryMyBulkJobsArgs = {
  limit?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryMyEventsArgs = {
  project?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryPreviewMissingContentProgressArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryPreviewMissingScoreJournalArgs = {
  achievementId: Scalars['ID']['input'];
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryProjectArgs = {
  id: Scalars['ID']['input'];
};


export type QueryProjectsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<ProjectFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryQuizArgs = {
  id: Scalars['ID']['input'];
};


export type QueryQuizResultsArgs = {
  quizId: Scalars['ID']['input'];
};


export type QueryQuizSessionArgs = {
  id: Scalars['ID']['input'];
};


export type QueryQuizSessionsArgs = {
  quizId: Scalars['ID']['input'];
  state?: InputMaybe<QuizSessionState>;
};


export type QueryQuizSubmissionArgs = {
  id: Scalars['ID']['input'];
};


export type QueryQuizSubmissionsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  quizId: Scalars['ID']['input'];
  userId?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryQuizzesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<QuizFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryScoreJournalArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<ScoreJournalFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  projectId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type QuerySuperteamArgs = {
  id: Scalars['ID']['input'];
};


export type QuerySuperteamsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<SuperTeamFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryTeamArgs = {
  id: Scalars['ID']['input'];
};


export type QueryTeamByJoinCodeArgs = {
  code: Scalars['String']['input'];
  projectId: Scalars['ID']['input'];
};


export type QueryTeamsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<TeamFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryUserArgs = {
  id: Scalars['ID']['input'];
};


export type QueryUserRolesArgs = {
  userId: Scalars['ID']['input'];
};


export type QueryUsersArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  filter?: InputMaybe<UserFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryUsersToAddToProjectCountArgs = {
  projectId: Scalars['ID']['input'];
  target: AddUsersToProjectTargetInput;
};


export type QueryUsersWithRoleArgs = {
  role: RoleType;
  scopeId?: InputMaybe<Scalars['ID']['input']>;
  scopeType?: InputMaybe<ScopeType>;
};


export type QueryWebhookArgs = {
  id: Scalars['ID']['input'];
};


export type QueryWebhooksArgs = {
  projectId: Scalars['ID']['input'];
};

export type Quiz = {
  __typename?: 'Quiz';
  allowRetakes: Scalars['Boolean']['output'];
  challenge: Challenge;
  completionPoints: Scalars['Int']['output'];
  description: Scalars['String']['output'];
  endTime?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  name: Scalars['String']['output'];
  project: Project;
  questions: Array<QuizQuestion>;
  randomizeQuestions: Scalars['Boolean']['output'];
  revealCorrectAnswers: Scalars['Boolean']['output'];
  sessions: Array<QuizSession>;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  userActiveSession?: Maybe<QuizSession>;
  userActiveSubmission?: Maybe<QuizSubmission>;
  userAvailableBetPoints?: Maybe<Scalars['Int']['output']>;
  userCanStart: Scalars['Boolean']['output'];
  userSessions: Array<QuizSession>;
  userSubmissions: Array<QuizSubmission>;
};


export type QuizSessionsArgs = {
  state?: InputMaybe<QuizSessionState>;
};

export enum QuizAccessSourceType {
  All = 'ALL',
  Church = 'CHURCH',
  Direct = 'DIRECT',
  SuperTeam = 'SUPER_TEAM',
  Team = 'TEAM'
}

export type QuizAchievement = Achievement & {
  __typename?: 'QuizAchievement';
  achievedAt?: Maybe<Scalars['DateTime']['output']>;
  awardableFrom?: Maybe<Scalars['DateTime']['output']>;
  awardedUserCount: Scalars['Int']['output'];
  celebratedAt?: Maybe<Scalars['DateTime']['output']>;
  challenge?: Maybe<Challenge>;
  descriptionCompleted: Scalars['String']['output'];
  descriptionPending: Scalars['String']['output'];
  event?: Maybe<Event>;
  hidden: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  /** @deprecated Use imageCompletedObject instead */
  imageCompleted: Scalars['String']['output'];
  imageCompletedObject: Image;
  /** @deprecated Use imagePendingObject instead */
  imagePending: Scalars['String']['output'];
  imagePendingObject: Image;
  minScorePercentage?: Maybe<Scalars['Int']['output']>;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  quiz?: Maybe<Quiz>;
  requireCompletion: Scalars['Boolean']['output'];
  translationStatus: Array<TranslationFieldStatus>;
};

export enum QuizAnswerLabelStyle {
  Alpha = 'ALPHA',
  None = 'NONE',
  Numeric = 'NUMERIC'
}

export type QuizChallenge = Challenge & {
  __typename?: 'QuizChallenge';
  buttonText: Scalars['String']['output'];
  completionCount: Scalars['Int']['output'];
  description: Scalars['HTML']['output'];
  endTime?: Maybe<Scalars['DateTime']['output']>;
  event?: Maybe<Event>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  project: Project;
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  quiz: Quiz;
  requiresSuperTeamMembership: Scalars['Boolean']['output'];
  requiresTeamMembership: Scalars['Boolean']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  userCompletedAt?: Maybe<Scalars['DateTime']['output']>;
  userEnrolledAt?: Maybe<Scalars['DateTime']['output']>;
  visibleAt?: Maybe<Scalars['DateTime']['output']>;
};

export type QuizConnection = {
  __typename?: 'QuizConnection';
  edges: Array<QuizEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type QuizCountAchievement = Achievement & {
  __typename?: 'QuizCountAchievement';
  achievedAt?: Maybe<Scalars['DateTime']['output']>;
  awardableFrom?: Maybe<Scalars['DateTime']['output']>;
  awardedUserCount: Scalars['Int']['output'];
  celebratedAt?: Maybe<Scalars['DateTime']['output']>;
  challenge?: Maybe<Challenge>;
  completedItemCount: Scalars['Int']['output'];
  descriptionCompleted: Scalars['String']['output'];
  descriptionPending: Scalars['String']['output'];
  event?: Maybe<Event>;
  hidden: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  /** @deprecated Use imageCompletedObject instead */
  imageCompleted: Scalars['String']['output'];
  imageCompletedObject: Image;
  /** @deprecated Use imagePendingObject instead */
  imagePending: Scalars['String']['output'];
  imagePendingObject: Image;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  quizzes: Array<Quiz>;
  requiredCount: Scalars['Int']['output'];
  totalItems: Scalars['Int']['output'];
  translationStatus: Array<TranslationFieldStatus>;
};

export type QuizEdge = {
  __typename?: 'QuizEdge';
  cursor: Scalars['String']['output'];
  node: Quiz;
};

export type QuizFilter = {
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
};

export type QuizOrderingItem = {
  __typename?: 'QuizOrderingItem';
  correctOrder?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  itemText: Scalars['String']['output'];
  question: QuizQuestion;
};

export type QuizPredefinedAnswer = {
  __typename?: 'QuizPredefinedAnswer';
  answerOrder: Scalars['Int']['output'];
  answerText: Scalars['String']['output'];
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  question: QuizQuestion;
  translationStatus: Array<TranslationFieldStatus>;
};

export type QuizQuestion = {
  bettingEnabled: Scalars['Boolean']['output'];
  bettingMaxAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMaxPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMinAbsolute?: Maybe<Scalars['Int']['output']>;
  bettingMinPercentage?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierCorrect?: Maybe<Scalars['Float']['output']>;
  bettingMultiplierWrong?: Maybe<Scalars['Float']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  points?: Maybe<Scalars['Int']['output']>;
  questionOrder: Scalars['Int']['output'];
  questionText: Scalars['String']['output'];
  quiz: Quiz;
  timeoutSeconds?: Maybe<Scalars['Int']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
};

/** Per-question aggregates, one implementation per question type. */
export type QuizQuestionResults = {
  question: QuizQuestion;
  /**
   * Submissions that answered this question. Every percentage below is a share
   * of this, never of the quiz-wide submission count.
   */
  responseCount: Scalars['Int']['output'];
};

export enum QuizQuestionType {
  FreeText = 'FREE_TEXT',
  Json = 'JSON',
  MapPin = 'MAP_PIN',
  Number = 'NUMBER',
  Ordering = 'ORDERING',
  Predefined = 'PREDEFINED'
}

export type QuizResponse = {
  answeredAt?: Maybe<Scalars['DateTime']['output']>;
  betAmount?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  isCorrect?: Maybe<Scalars['Boolean']['output']>;
  journalEntry?: Maybe<ScoreJournal>;
  pointsEarned?: Maybe<Scalars['Int']['output']>;
  question: QuizQuestion;
  settledBetMultiplier?: Maybe<Scalars['Float']['output']>;
  submission: QuizSubmission;
  timeSpentSeconds?: Maybe<Scalars['Int']['output']>;
};

export type QuizResults = {
  __typename?: 'QuizResults';
  averageMaxScore?: Maybe<Scalars['Float']['output']>;
  averageScore?: Maybe<Scalars['Float']['output']>;
  averageScorePercentage?: Maybe<Scalars['Float']['output']>;
  /** Distinct users behind those submissions. */
  participantCount: Scalars['Int']['output'];
  questions: Array<QuizQuestionResults>;
  quiz: Quiz;
  /** Submissions created outside a session (M2M imports) are not counted here. */
  sessionCount: Scalars['Int']['output'];
  /** Completed submissions across all sessions. */
  submissionCount: Scalars['Int']['output'];
};

export type QuizSession = {
  __typename?: 'QuizSession';
  accessCount: Scalars['Int']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy: User;
  finishAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  lockAt?: Maybe<Scalars['DateTime']['output']>;
  name?: Maybe<Scalars['String']['output']>;
  openAt?: Maybe<Scalars['DateTime']['output']>;
  quiz: Quiz;
  state: QuizSessionState;
  submissionCount: Scalars['Int']['output'];
  userHasAccess: Scalars['Boolean']['output'];
  userSubmission?: Maybe<QuizSubmission>;
};

export enum QuizSessionState {
  Draft = 'DRAFT',
  Finished = 'FINISHED',
  Locked = 'LOCKED',
  Open = 'OPEN'
}

export type QuizSubmission = {
  __typename?: 'QuizSubmission';
  autoSubmitted: Scalars['Boolean']['output'];
  completedAt?: Maybe<Scalars['DateTime']['output']>;
  expiresAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  isExpired: Scalars['Boolean']['output'];
  maxScore?: Maybe<Scalars['Int']['output']>;
  orderedQuestions: Array<QuizQuestion>;
  pointsAwarded?: Maybe<Scalars['Int']['output']>;
  questionOrder: Array<Scalars['ID']['output']>;
  quiz: Quiz;
  responses: Array<QuizResponse>;
  score?: Maybe<Scalars['Int']['output']>;
  scorePercentage?: Maybe<Scalars['Float']['output']>;
  session?: Maybe<QuizSession>;
  startedAt: Scalars['DateTime']['output'];
  user: User;
};

export type QuizSubmissionConnection = {
  __typename?: 'QuizSubmissionConnection';
  edges: Array<QuizSubmissionEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type QuizSubmissionEdge = {
  __typename?: 'QuizSubmissionEdge';
  cursor: Scalars['String']['output'];
  node: QuizSubmission;
};

export type RecalculateResult = {
  __typename?: 'RecalculateResult';
  awarded: Scalars['Int']['output'];
  userIds: Array<Scalars['ID']['output']>;
};

export type RecordBetResultInput = {
  pointsEarned: Scalars['Int']['input'];
  responseId: Scalars['ID']['input'];
  sendNotification?: InputMaybe<Scalars['Boolean']['input']>;
};

export type RegisterPushSubscriptionInput = {
  auth: Scalars['String']['input'];
  endpoint: Scalars['String']['input'];
  p256dh: Scalars['String']['input'];
};

export type RevokeRoleInput = {
  role: RoleType;
  scopeId?: InputMaybe<Scalars['ID']['input']>;
  scopeType?: InputMaybe<ScopeType>;
  userId: Scalars['ID']['input'];
};

export type RoleScope = {
  __typename?: 'RoleScope';
  church?: Maybe<Church>;
  id: Scalars['ID']['output'];
  project?: Maybe<Project>;
  team?: Maybe<Team>;
  type: ScopeType;
};

export enum RoleType {
  Admin = 'ADMIN',
  ChurchAdmin = 'CHURCH_ADMIN',
  M2M = 'M2M',
  ProjectAdmin = 'PROJECT_ADMIN',
  Superadmin = 'SUPERADMIN',
  TeamLead = 'TEAM_LEAD',
  User = 'USER'
}

export enum ScopeType {
  Church = 'CHURCH',
  Project = 'PROJECT',
  Team = 'TEAM'
}

export type ScoreJournal = {
  __typename?: 'ScoreJournal';
  awardedBy?: Maybe<User>;
  challenge?: Maybe<Challenge>;
  createdAt: Scalars['DateTime']['output'];
  event?: Maybe<Event>;
  id: Scalars['ID']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  reason?: Maybe<Scalars['String']['output']>;
  source?: Maybe<ScoreSource>;
  sourceType: ScoreSourceType;
  user: User;
};

export type ScoreJournalConnection = {
  __typename?: 'ScoreJournalConnection';
  edges: Array<ScoreJournalEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ScoreJournalEdge = {
  __typename?: 'ScoreJournalEdge';
  cursor: Scalars['String']['output'];
  node: ScoreJournal;
};

export type ScoreJournalFilter = {
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  sourceType?: InputMaybe<ScoreSourceType>;
  userId?: InputMaybe<Scalars['ID']['input']>;
};

export type ScoreSource = ContentAchievement | Event | ExternalChallenge | PluginChallenge | QuizAchievement | QuizChallenge | QuizCountAchievement | SimpleAchievement | SimpleChallenge | StreakAchievement;

export enum ScoreSourceType {
  Achievement = 'ACHIEVEMENT',
  Bet = 'BET',
  Challenge = 'CHALLENGE',
  Event = 'EVENT',
  Manual = 'MANUAL'
}

export type SendPushNotificationInput = {
  allUsers?: InputMaybe<Scalars['Boolean']['input']>;
  body: Scalars['String']['input'];
  eventIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  projectIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  tag?: InputMaybe<Scalars['String']['input']>;
  teamIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  title: Scalars['String']['input'];
  type: NotificationType;
  url?: InputMaybe<Scalars['String']['input']>;
  userIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type SendPushNotificationResult = {
  __typename?: 'SendPushNotificationResult';
  failedDeliveries: Scalars['Int']['output'];
  success: Scalars['Boolean']['output'];
  successfulDeliveries: Scalars['Int']['output'];
  totalRecipients: Scalars['Int']['output'];
};

export type SetNotificationPreferenceInput = {
  enabled: Scalars['Boolean']['input'];
  notificationType: NotificationType;
};

export type Setting = {
  __typename?: 'Setting';
  description?: Maybe<Scalars['String']['output']>;
  /**
   * False for a row the application does not know about. Writing is restricted
   * to known keys, so a row added to the database is not writable through the
   * API by virtue of existing.
   */
  editable: Scalars['Boolean']['output'];
  /**
   * The environment variable this setting overrides, when it backs one. Null
   * for application data such as current_project_id.
   */
  envVar?: Maybe<Scalars['String']['output']>;
  key: Scalars['String']['output'];
  /**
   * True when the value is only read while the process starts up, so a change
   * takes effect on the next restart rather than immediately.
   */
  requiresRestart: Scalars['Boolean']['output'];
  updatedAt: Scalars['DateTime']['output'];
  /** Canonical string form of whichever value column valueType names. */
  value: Scalars['String']['output'];
  valueType: SettingValueType;
};

export type SettingInput = {
  key: Scalars['String']['input'];
  value: Scalars['String']['input'];
};

export enum SettingValueType {
  Bool = 'BOOL',
  Float = 'FLOAT',
  Int = 'INT',
  Json = 'JSON',
  Text = 'TEXT'
}

export type SimpleAchievement = Achievement & {
  __typename?: 'SimpleAchievement';
  achievedAt?: Maybe<Scalars['DateTime']['output']>;
  awardableFrom?: Maybe<Scalars['DateTime']['output']>;
  awardedUserCount: Scalars['Int']['output'];
  celebratedAt?: Maybe<Scalars['DateTime']['output']>;
  challenge?: Maybe<Challenge>;
  descriptionCompleted: Scalars['String']['output'];
  descriptionPending: Scalars['String']['output'];
  event?: Maybe<Event>;
  hidden: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  /** @deprecated Use imageCompletedObject instead */
  imageCompleted: Scalars['String']['output'];
  imageCompletedObject: Image;
  /** @deprecated Use imagePendingObject instead */
  imagePending: Scalars['String']['output'];
  imagePendingObject: Image;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  translationStatus: Array<TranslationFieldStatus>;
};

export type SimpleChallenge = Challenge & {
  __typename?: 'SimpleChallenge';
  allowSelfCompletion: Scalars['Boolean']['output'];
  buttonText: Scalars['String']['output'];
  completionCount: Scalars['Int']['output'];
  description: Scalars['HTML']['output'];
  endTime?: Maybe<Scalars['DateTime']['output']>;
  event?: Maybe<Event>;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  name: Scalars['String']['output'];
  notificationText: Scalars['String']['output'];
  project: Project;
  publishedAt?: Maybe<Scalars['DateTime']['output']>;
  requiresSuperTeamMembership: Scalars['Boolean']['output'];
  requiresTeamMembership: Scalars['Boolean']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  translationStatus: Array<TranslationFieldStatus>;
  userCompletedAt?: Maybe<Scalars['DateTime']['output']>;
  userEnrolledAt?: Maybe<Scalars['DateTime']['output']>;
  visibleAt?: Maybe<Scalars['DateTime']['output']>;
};

export type StreakAchievement = Achievement & {
  __typename?: 'StreakAchievement';
  achievedAt?: Maybe<Scalars['DateTime']['output']>;
  awardableFrom?: Maybe<Scalars['DateTime']['output']>;
  awardedUserCount: Scalars['Int']['output'];
  celebratedAt?: Maybe<Scalars['DateTime']['output']>;
  challenge?: Maybe<Challenge>;
  completedItemCount: Scalars['Int']['output'];
  descriptionCompleted: Scalars['String']['output'];
  descriptionPending: Scalars['String']['output'];
  event?: Maybe<Event>;
  hidden: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  /** @deprecated Use imageCompletedObject instead */
  imageCompleted: Scalars['String']['output'];
  imageCompletedObject: Image;
  /** @deprecated Use imagePendingObject instead */
  imagePending: Scalars['String']['output'];
  imagePendingObject: Image;
  items: Array<ContentItem>;
  name: Scalars['String']['output'];
  nextItem?: Maybe<ContentItem>;
  notificationText: Scalars['String']['output'];
  points: Scalars['Int']['output'];
  project: Project;
  totalItems: Scalars['Int']['output'];
  translationStatus: Array<TranslationFieldStatus>;
  userCompletedItems: Array<ContentItem>;
};

export type SubmitFeedbackInput = {
  canContactMe: Scalars['Boolean']['input'];
  device: DeviceMetadata;
  message: Scalars['String']['input'];
  projectId?: InputMaybe<Scalars['ID']['input']>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
};

export type SubmitQuizAnswerInput = {
  betAmount?: InputMaybe<Scalars['Int']['input']>;
  jsonResponse?: InputMaybe<Scalars['JSON']['input']>;
  mapPosition?: InputMaybe<MapPointInput>;
  numberResponse?: InputMaybe<Scalars['Float']['input']>;
  questionId: Scalars['ID']['input'];
  selectedAnswerIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  submittedOrder?: InputMaybe<Array<Scalars['ID']['input']>>;
  textResponse?: InputMaybe<Scalars['String']['input']>;
  timeSpentSeconds?: InputMaybe<Scalars['Int']['input']>;
};

export type SuperTeam = {
  __typename?: 'SuperTeam';
  color?: Maybe<Scalars['String']['output']>;
  description: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  members: UserConnection;
  name: Scalars['String']['output'];
  parentProject: Project;
  teams: Array<Team>;
};


export type SuperTeamMembersArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};

export type SuperTeamConnection = {
  __typename?: 'SuperTeamConnection';
  edges: Array<SuperTeamEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type SuperTeamEdge = {
  __typename?: 'SuperTeamEdge';
  cursor: Scalars['String']['output'];
  node: SuperTeam;
};

export type SuperTeamFilter = {
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  maxMembers?: InputMaybe<Scalars['Int']['input']>;
  maxTeams?: InputMaybe<Scalars['Int']['input']>;
  minMembers?: InputMaybe<Scalars['Int']['input']>;
  minTeams?: InputMaybe<Scalars['Int']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
};

export type SyncUserResult = {
  __typename?: 'SyncUserResult';
  churchLockSkipped: Scalars['Boolean']['output'];
  churchUpdated: Scalars['Boolean']['output'];
  contentEventsProcessed: Scalars['Int']['output'];
  genderUpdated: Scalars['Boolean']['output'];
  personUuidUpdated: Scalars['Boolean']['output'];
  user: User;
};

export type Team = {
  __typename?: 'Team';
  averageAge?: Maybe<Scalars['Float']['output']>;
  description: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  joinCode: Scalars['String']['output'];
  leaderboardExcluded: Scalars['Boolean']['output'];
  memberLeaderboard: Array<LeaderboardEntry>;
  members: Array<TeamMember>;
  name: Scalars['String']['output'];
  parentProject: Project;
  superTeam?: Maybe<SuperTeam>;
};

export type TeamConnection = {
  __typename?: 'TeamConnection';
  edges: Array<TeamEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type TeamEdge = {
  __typename?: 'TeamEdge';
  cursor: Scalars['String']['output'];
  node: Team;
};

export type TeamFilter = {
  churchId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  maxMembers?: InputMaybe<Scalars['Int']['input']>;
  minMembers?: InputMaybe<Scalars['Int']['input']>;
  noSuperTeam?: InputMaybe<Scalars['Boolean']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  superTeamId?: InputMaybe<Scalars['ID']['input']>;
};

export type TeamMember = {
  __typename?: 'TeamMember';
  church: Church;
  countsTowardScores: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  isTeamLead: Scalars['Boolean']['output'];
  joinedAt: Scalars['String']['output'];
  name: Scalars['String']['output'];
  user: User;
};

export enum TeamScoreDistributionMode {
  Each = 'EACH',
  Split = 'SPLIT'
}

export type TranslationFieldStatus = {
  __typename?: 'TranslationFieldStatus';
  fields: Array<Scalars['String']['output']>;
  languageCode: Scalars['String']['output'];
};

export type UpdateAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted?: InputMaybe<Scalars['String']['input']>;
  descriptionPending?: InputMaybe<Scalars['String']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden?: InputMaybe<Scalars['Boolean']['input']>;
  imageCompleted?: InputMaybe<Scalars['String']['input']>;
  imagePending?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  notificationText?: InputMaybe<Scalars['String']['input']>;
  points?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateChallengeInput = {
  allowSelfCompletion?: InputMaybe<Scalars['Boolean']['input']>;
  buttonText?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['HTML']['input']>;
  endTime?: InputMaybe<Scalars['DateTime']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  notificationText?: InputMaybe<Scalars['String']['input']>;
  pluginChallengeId?: InputMaybe<Scalars['String']['input']>;
  publishedAt?: InputMaybe<Scalars['DateTime']['input']>;
  requiresSuperTeamMembership?: InputMaybe<Scalars['Boolean']['input']>;
  requiresTeamMembership?: InputMaybe<Scalars['Boolean']['input']>;
  startedAt?: InputMaybe<Scalars['DateTime']['input']>;
  url?: InputMaybe<Scalars['String']['input']>;
  visibleAt?: InputMaybe<Scalars['DateTime']['input']>;
};

export type UpdateChurchInput = {
  category?: InputMaybe<ChurchCategory>;
  country?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateContentAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted?: InputMaybe<Scalars['String']['input']>;
  descriptionPending?: InputMaybe<Scalars['String']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden?: InputMaybe<Scalars['Boolean']['input']>;
  imageCompleted?: InputMaybe<Scalars['String']['input']>;
  imagePending?: InputMaybe<Scalars['String']['input']>;
  items?: InputMaybe<Array<ContentItemInput>>;
  name?: InputMaybe<Scalars['String']['input']>;
  notificationText?: InputMaybe<Scalars['String']['input']>;
  points?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateEventInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  endDate?: InputMaybe<Scalars['DateTime']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  startDate?: InputMaybe<Scalars['DateTime']['input']>;
};

/**
 * Partial update: an omitted field keeps its current value. Send an empty string
 * for `description` or `imageUrl` to clear it.
 */
export type UpdateExternalLinkInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  title?: InputMaybe<Scalars['String']['input']>;
  url?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateLeaderboardConfigInput = {
  entityType: LeaderboardEntityType;
  filter?: InputMaybe<LeaderboardFilter>;
  isActive: Scalars['Boolean']['input'];
  limitMode?: InputMaybe<LeaderboardLimitMode>;
  maxEntries?: InputMaybe<Scalars['Int']['input']>;
  name: Scalars['String']['input'];
  sortOrder: Scalars['Int']['input'];
};

export type UpdateProjectInput = {
  branding?: InputMaybe<BrandingInput>;
  description?: InputMaybe<Scalars['String']['input']>;
  endDate?: InputMaybe<Scalars['DateTime']['input']>;
  infoMessage?: InputMaybe<Scalars['String']['input']>;
  infoMessageEnd?: InputMaybe<Scalars['DateTime']['input']>;
  infoMessageStart?: InputMaybe<Scalars['DateTime']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  rules?: InputMaybe<Scalars['String']['input']>;
  startDate?: InputMaybe<Scalars['DateTime']['input']>;
};

export type UpdateQuizAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  descriptionCompleted?: InputMaybe<Scalars['String']['input']>;
  descriptionPending?: InputMaybe<Scalars['String']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden?: InputMaybe<Scalars['Boolean']['input']>;
  imageCompleted?: InputMaybe<Scalars['String']['input']>;
  imagePending?: InputMaybe<Scalars['String']['input']>;
  minScorePercentage?: InputMaybe<Scalars['Int']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  notificationText?: InputMaybe<Scalars['String']['input']>;
  points?: InputMaybe<Scalars['Int']['input']>;
  quizId?: InputMaybe<Scalars['ID']['input']>;
  requireCompletion?: InputMaybe<Scalars['Boolean']['input']>;
};

export type UpdateQuizAnswerInput = {
  betAmount?: InputMaybe<Scalars['Int']['input']>;
  jsonResponse?: InputMaybe<Scalars['JSON']['input']>;
  mapPosition?: InputMaybe<MapPointInput>;
  numberResponse?: InputMaybe<Scalars['Float']['input']>;
  selectedAnswerIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  submittedOrder?: InputMaybe<Array<Scalars['ID']['input']>>;
  textResponse?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateQuizCountAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted?: InputMaybe<Scalars['String']['input']>;
  descriptionPending?: InputMaybe<Scalars['String']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden?: InputMaybe<Scalars['Boolean']['input']>;
  imageCompleted?: InputMaybe<Scalars['String']['input']>;
  imagePending?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  notificationText?: InputMaybe<Scalars['String']['input']>;
  points?: InputMaybe<Scalars['Int']['input']>;
  quizIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  requiredCount?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateQuizInput = {
  allowRetakes?: InputMaybe<Scalars['Boolean']['input']>;
  completionPoints?: InputMaybe<Scalars['Int']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  endTime?: InputMaybe<Scalars['DateTime']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  randomizeQuestions?: InputMaybe<Scalars['Boolean']['input']>;
  revealCorrectAnswers?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateQuizQuestionInput = {
  allowMultipleSelection?: InputMaybe<Scalars['Boolean']['input']>;
  answerLabelStyle?: InputMaybe<QuizAnswerLabelStyle>;
  bettingEnabled?: InputMaybe<Scalars['Boolean']['input']>;
  bettingMaxAbsolute?: InputMaybe<Scalars['Int']['input']>;
  bettingMaxPercentage?: InputMaybe<Scalars['Float']['input']>;
  bettingMinAbsolute?: InputMaybe<Scalars['Int']['input']>;
  bettingMinPercentage?: InputMaybe<Scalars['Float']['input']>;
  bettingMultiplierCorrect?: InputMaybe<Scalars['Float']['input']>;
  bettingMultiplierWrong?: InputMaybe<Scalars['Float']['input']>;
  clearBettingMaxAbsolute?: InputMaybe<Scalars['Boolean']['input']>;
  clearBettingMaxPercentage?: InputMaybe<Scalars['Boolean']['input']>;
  clearBettingMinAbsolute?: InputMaybe<Scalars['Boolean']['input']>;
  clearBettingMinPercentage?: InputMaybe<Scalars['Boolean']['input']>;
  clearBettingMultiplierCorrect?: InputMaybe<Scalars['Boolean']['input']>;
  clearBettingMultiplierWrong?: InputMaybe<Scalars['Boolean']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  mapPin?: InputMaybe<MapPinConfigInput>;
  maxValue?: InputMaybe<Scalars['Float']['input']>;
  minValue?: InputMaybe<Scalars['Float']['input']>;
  orderingItems?: InputMaybe<Array<CreateOrderingItemInput>>;
  points?: InputMaybe<Scalars['Int']['input']>;
  predefinedAnswers?: InputMaybe<Array<CreatePredefinedAnswerInput>>;
  questionOrder?: InputMaybe<Scalars['Int']['input']>;
  questionText?: InputMaybe<Scalars['String']['input']>;
  stepValue?: InputMaybe<Scalars['Float']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateQuizSessionInput = {
  finishAt?: InputMaybe<Scalars['DateTime']['input']>;
  lockAt?: InputMaybe<Scalars['DateTime']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  openAt?: InputMaybe<Scalars['DateTime']['input']>;
};

export type UpdateStreakAchievementInput = {
  awardableFrom?: InputMaybe<Scalars['DateTime']['input']>;
  challengeId?: InputMaybe<Scalars['ID']['input']>;
  descriptionCompleted?: InputMaybe<Scalars['String']['input']>;
  descriptionPending?: InputMaybe<Scalars['String']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  hidden?: InputMaybe<Scalars['Boolean']['input']>;
  imageCompleted?: InputMaybe<Scalars['String']['input']>;
  imagePending?: InputMaybe<Scalars['String']['input']>;
  items?: InputMaybe<Array<ContentItemInput>>;
  name?: InputMaybe<Scalars['String']['input']>;
  notificationText?: InputMaybe<Scalars['String']['input']>;
  points?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateSuperTeamInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  imageUrl?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateTeamInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  leaderboardExcluded?: InputMaybe<Scalars['Boolean']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateWebhookInput = {
  active?: InputMaybe<Scalars['Boolean']['input']>;
  includeEventData?: InputMaybe<Scalars['Boolean']['input']>;
  includeUserData?: InputMaybe<Scalars['Boolean']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  secret?: InputMaybe<Scalars['String']['input']>;
  url?: InputMaybe<Scalars['String']['input']>;
};

export type User = {
  __typename?: 'User';
  age?: Maybe<Scalars['Int']['output']>;
  birthdate: Scalars['String']['output'];
  church: Church;
  churchId: Scalars['ID']['output'];
  churchLockedUntil?: Maybe<Scalars['DateTime']['output']>;
  consentStatus: ConsentStatus;
  createdAt: Scalars['DateTime']['output'];
  email: Scalars['String']['output'];
  events: Array<Event>;
  gender: Gender;
  id: Scalars['ID']['output'];
  image?: Maybe<Image>;
  language: Scalars['String']['output'];
  membersId: Scalars['ID']['output'];
  name: Scalars['String']['output'];
  personUuid?: Maybe<Scalars['ID']['output']>;
  points: Scalars['Int']['output'];
  /**
   * Point totals per project, most recently active first. `points(projectId:)`
   * takes one project at a time, and the set is not known up front.
   */
  pointsByProject: Array<UserProjectPoints>;
  projects: Array<Project>;
  roles: Array<UserRole>;
  /** Set when the user was erased (GDPR); the row is then an anonymized tombstone. */
  scrubbedAt?: Maybe<Scalars['DateTime']['output']>;
  superTeams: Array<SuperTeam>;
  teams: Array<Team>;
};


export type UserPointsArgs = {
  projectId: Scalars['ID']['input'];
};

export type UserConnection = {
  __typename?: 'UserConnection';
  edges: Array<UserEdge>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type UserConsent = {
  __typename?: 'UserConsent';
  action: ConsentAction;
  actionDate: Scalars['DateTime']['output'];
  consent: Consent;
  id: Scalars['ID']['output'];
};

export type UserConsentHistoryEntry = {
  __typename?: 'UserConsentHistoryEntry';
  action: ConsentAction;
  consent: Consent;
  externalConsentId?: Maybe<Scalars['String']['output']>;
  externalTimestamp?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  occurredAt: Scalars['DateTime']['output'];
  source?: Maybe<Scalars['String']['output']>;
};

export type UserEdge = {
  __typename?: 'UserEdge';
  cursor: Scalars['String']['output'];
  node: User;
};

export type UserFeedback = {
  __typename?: 'UserFeedback';
  appVersion?: Maybe<Scalars['String']['output']>;
  canContactMe: Scalars['Boolean']['output'];
  contextUrl?: Maybe<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  handledAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  locale?: Maybe<Scalars['String']['output']>;
  message: Scalars['String']['output'];
  platform?: Maybe<Scalars['String']['output']>;
  projectId?: Maybe<Scalars['ID']['output']>;
  screenHeight?: Maybe<Scalars['Int']['output']>;
  screenWidth?: Maybe<Scalars['Int']['output']>;
  tags: Array<Scalars['String']['output']>;
  timezone?: Maybe<Scalars['String']['output']>;
  user: User;
  userAgent?: Maybe<Scalars['String']['output']>;
  userId: Scalars['ID']['output'];
};

export type UserFilter = {
  churchId?: InputMaybe<Scalars['ID']['input']>;
  eventId?: InputMaybe<Scalars['ID']['input']>;
  gender?: InputMaybe<Gender>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  maxAge?: InputMaybe<Scalars['Int']['input']>;
  minAge?: InputMaybe<Scalars['Int']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
  query?: InputMaybe<Scalars['String']['input']>;
  teamId?: InputMaybe<Scalars['ID']['input']>;
};

/** A user's point total within one project. */
export type UserProjectPoints = {
  __typename?: 'UserProjectPoints';
  points: Scalars['Int']['output'];
  projectId: Scalars['ID']['output'];
  projectName: Scalars['String']['output'];
};

export type UserRole = {
  __typename?: 'UserRole';
  id: Scalars['ID']['output'];
  role: RoleType;
  scope?: Maybe<RoleScope>;
  user: User;
};

export type UserScore = {
  __typename?: 'UserScore';
  name: Scalars['String']['output'];
  totalScore: Scalars['Int']['output'];
  userId: Scalars['ID']['output'];
};

export type Webhook = {
  __typename?: 'Webhook';
  active: Scalars['Boolean']['output'];
  createdAt: Scalars['DateTime']['output'];
  eventType: WebhookEventType;
  hasSecret: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  includeEventData: Scalars['Boolean']['output'];
  includeUserData: Scalars['Boolean']['output'];
  name: Scalars['String']['output'];
  project: Project;
  recentLogs: Array<WebhookLog>;
  updatedAt: Scalars['DateTime']['output'];
  url: Scalars['String']['output'];
};


export type WebhookRecentLogsArgs = {
  first?: InputMaybe<Scalars['Int']['input']>;
};

export enum WebhookEventType {
  ExternalContentEvent = 'EXTERNAL_CONTENT_EVENT',
  PointsAwarded = 'POINTS_AWARDED',
  QuizFinalized = 'QUIZ_FINALIZED',
  QuizSessionFinished = 'QUIZ_SESSION_FINISHED',
  TeamNameChanged = 'TEAM_NAME_CHANGED'
}

export type WebhookLog = {
  __typename?: 'WebhookLog';
  createdAt: Scalars['DateTime']['output'];
  durationMs: Scalars['Int']['output'];
  errorMessage?: Maybe<Scalars['String']['output']>;
  eventType: WebhookEventType;
  id: Scalars['ID']['output'];
  requestPayload: Scalars['JSON']['output'];
  responseBody?: Maybe<Scalars['String']['output']>;
  responseStatusCode?: Maybe<Scalars['Int']['output']>;
};

export type GetMeQueryVariables = Exact<{ [key: string]: never; }>;


export type GetMeQuery = { __typename?: 'Query', me: { __typename?: 'User', id: string, name: string, email: string, membersId: string, language: string, gender: Gender, birthdate: string, age?: number | null, createdAt: any, image?: { __typename?: 'Image', url: string } | null, church: { __typename?: 'Church', id: string, name: string, country: string, category: ChurchCategory }, roles: Array<{ __typename?: 'UserRole', id: string, role: RoleType, scope?: { __typename?: 'RoleScope', id: string, type: ScopeType, church?: { __typename?: 'Church', id: string } | null, team?: { __typename?: 'Team', id: string } | null, project?: { __typename?: 'Project', id: string } | null } | null }> } };

type AchievementBadgeFields_ContentAchievement_Fragment = { __typename: 'ContentAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } };

type AchievementBadgeFields_QuizAchievement_Fragment = { __typename: 'QuizAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } };

type AchievementBadgeFields_QuizCountAchievement_Fragment = { __typename: 'QuizCountAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } };

type AchievementBadgeFields_SimpleAchievement_Fragment = { __typename: 'SimpleAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } };

type AchievementBadgeFields_StreakAchievement_Fragment = { __typename: 'StreakAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } };

export type AchievementBadgeFieldsFragment =
  | AchievementBadgeFields_ContentAchievement_Fragment
  | AchievementBadgeFields_QuizAchievement_Fragment
  | AchievementBadgeFields_QuizCountAchievement_Fragment
  | AchievementBadgeFields_SimpleAchievement_Fragment
  | AchievementBadgeFields_StreakAchievement_Fragment
;

export type ColorSetFieldsFragment = { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string };

export type BrandingColorsFieldsFragment = { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } };

export type BrandingFieldsFragment = { __typename?: 'Branding', rounding: number, logoImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, bannerImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } };

type ChallengeFields_ExternalChallenge_Fragment = { __typename: 'ExternalChallenge', url: string, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type ChallengeFields_PluginChallenge_Fragment = { __typename: 'PluginChallenge', id: string, name: string, description: any, buttonText?: string | null, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type ChallengeFields_QuizChallenge_Fragment = { __typename: 'QuizChallenge', id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, quiz: { __typename?: 'Quiz', timeoutSeconds?: number | null, randomizeQuestions: boolean, revealCorrectAnswers: boolean, allowRetakes: boolean, completionPoints: number, endTime?: any | null, userCanStart: boolean, userActiveSubmission?: { __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, autoSubmitted: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null } | null, userActiveSession?: { __typename?: 'QuizSession', id: string, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, userHasAccess: boolean } | null, userSubmissions: Array<{ __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, autoSubmitted: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null }> }, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type ChallengeFields_SimpleChallenge_Fragment = { __typename: 'SimpleChallenge', allowSelfCompletion: boolean, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

export type ChallengeFieldsFragment =
  | ChallengeFields_ExternalChallenge_Fragment
  | ChallengeFields_PluginChallenge_Fragment
  | ChallengeFields_QuizChallenge_Fragment
  | ChallengeFields_SimpleChallenge_Fragment
;

export type ExternalLinkFieldsFragment = { __typename?: 'ExternalLink', id: string, title: string, description?: string | null, url: string, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

export type ImageFieldsFragment = { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null };

export type LeaderboardEntryFieldsFragment = { __typename?: 'LeaderboardEntry', id: string, name: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> };

export type LeaderboardEntryWithDescriptionFieldsFragment = { __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> };

export type LeaderboardConfigFieldsFragment = { __typename?: 'LeaderboardConfig', id: string, name: string, entityType: LeaderboardEntityType, limitMode: LeaderboardLimitMode, maxEntries?: number | null, sortOrder: number, isActive: boolean, event?: { __typename?: 'Event', id: string, name: string } | null, filter?: { __typename?: 'LeaderboardFilterView', myChurch?: boolean | null, myTeam?: boolean | null, mySuperTeam?: boolean | null, minScore?: number | null, maxScore?: number | null, churchId?: string | null, country?: string | null, churchCategory?: ChurchCategory | null, gender?: Gender | null, teamId?: string | null, superTeamId?: string | null, ageRange?: { __typename?: 'AgeRange', min: number, max: number } | null } | null };

export type PredefinedAnswerFieldsFragment = { __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

type QuizQuestionFields_FreeTextQuestion_Fragment = { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

type QuizQuestionFields_JsonQuestion_Fragment = { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

type QuizQuestionFields_MapPinQuestion_Fragment = { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

type QuizQuestionFields_NumberQuestion_Fragment = { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

type QuizQuestionFields_OrderingQuestion_Fragment = { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

type QuizQuestionFields_PredefinedQuestion_Fragment = { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> };

export type QuizQuestionFieldsFragment =
  | QuizQuestionFields_FreeTextQuestion_Fragment
  | QuizQuestionFields_JsonQuestion_Fragment
  | QuizQuestionFields_MapPinQuestion_Fragment
  | QuizQuestionFields_NumberQuestion_Fragment
  | QuizQuestionFields_OrderingQuestion_Fragment
  | QuizQuestionFields_PredefinedQuestion_Fragment
;

type QuizQuestionUserFields_FreeTextQuestion_Fragment = { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type QuizQuestionUserFields_JsonQuestion_Fragment = { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type QuizQuestionUserFields_MapPinQuestion_Fragment = { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type QuizQuestionUserFields_NumberQuestion_Fragment = { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type QuizQuestionUserFields_OrderingQuestion_Fragment = { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

type QuizQuestionUserFields_PredefinedQuestion_Fragment = { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null };

export type QuizQuestionUserFieldsFragment =
  | QuizQuestionUserFields_FreeTextQuestion_Fragment
  | QuizQuestionUserFields_JsonQuestion_Fragment
  | QuizQuestionUserFields_MapPinQuestion_Fragment
  | QuizQuestionUserFields_NumberQuestion_Fragment
  | QuizQuestionUserFields_OrderingQuestion_Fragment
  | QuizQuestionUserFields_PredefinedQuestion_Fragment
;

export type QuizSubmissionResultFieldsFragment = { __typename?: 'QuizSubmission', id: string, completedAt?: any | null, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null };

export type TranslationStatusFragment = { __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> };

export type DeleteAchievementMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteAchievementMutation = { __typename?: 'Mutation', deleteAchievement: boolean };

export type UpdateAchievementMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateAchievementInput;
}>;


export type UpdateAchievementMutation = { __typename?: 'Mutation', updateAchievement:
    | { __typename?: 'ContentAchievement', id: string }
    | { __typename?: 'QuizAchievement', id: string }
    | { __typename?: 'QuizCountAchievement', id: string }
    | { __typename?: 'SimpleAchievement', id: string }
    | { __typename?: 'StreakAchievement', id: string }
   };

export type UpdateContentAchievementMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateContentAchievementInput;
}>;


export type UpdateContentAchievementMutation = { __typename?: 'Mutation', updateContentAchievement: { __typename?: 'ContentAchievement', id: string } };

export type UpdateStreakAchievementMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateStreakAchievementInput;
}>;


export type UpdateStreakAchievementMutation = { __typename?: 'Mutation', updateStreakAchievement: { __typename?: 'StreakAchievement', id: string } };

export type UpdateQuizAchievementMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateQuizAchievementInput;
}>;


export type UpdateQuizAchievementMutation = { __typename?: 'Mutation', updateQuizAchievement: { __typename?: 'QuizAchievement', id: string } };

export type UpdateQuizCountAchievementMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateQuizCountAchievementInput;
}>;


export type UpdateQuizCountAchievementMutation = { __typename?: 'Mutation', updateQuizCountAchievement: { __typename?: 'QuizCountAchievement', id: string } };

export type CreateQuizCountAchievementMutationVariables = Exact<{
  input: CreateQuizCountAchievementInput;
}>;


export type CreateQuizCountAchievementMutation = { __typename?: 'Mutation', createQuizCountAchievement: { __typename?: 'QuizCountAchievement', id: string } };

export type CreateContentAchievementMutationVariables = Exact<{
  input: CreateContentAchievementInput;
}>;


export type CreateContentAchievementMutation = { __typename?: 'Mutation', createContentAchievement: { __typename?: 'ContentAchievement', id: string } };

export type CreateQuizAchievementMutationVariables = Exact<{
  input: CreateQuizAchievementInput;
}>;


export type CreateQuizAchievementMutation = { __typename?: 'Mutation', createQuizAchievement: { __typename?: 'QuizAchievement', id: string } };

export type CreateStreakAchievementMutationVariables = Exact<{
  input: CreateStreakAchievementInput;
}>;


export type CreateStreakAchievementMutation = { __typename?: 'Mutation', createStreakAchievement: { __typename?: 'StreakAchievement', id: string } };

export type CreateSimpleAchievementMutationVariables = Exact<{
  input: CreateSimpleAchievementInput;
}>;


export type CreateSimpleAchievementMutation = { __typename?: 'Mutation', createSimpleAchievement: { __typename?: 'SimpleAchievement', id: string } };

export type ReorderAchievementsMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  achievementIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type ReorderAchievementsMutation = { __typename?: 'Mutation', reorderAchievements: Array<
    | { __typename?: 'ContentAchievement', id: string }
    | { __typename?: 'QuizAchievement', id: string }
    | { __typename?: 'QuizCountAchievement', id: string }
    | { __typename?: 'SimpleAchievement', id: string }
    | { __typename?: 'StreakAchievement', id: string }
  > };

export type RetryBulkJobMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type RetryBulkJobMutation = { __typename?: 'Mutation', retryBulkJob: { __typename?: 'BulkJob', id: string, operationType: string, status: BulkJobStatus } };

export type MarkAchievementCelebratedMutationVariables = Exact<{
  achievementId: Scalars['ID']['input'];
}>;


export type MarkAchievementCelebratedMutation = { __typename?: 'Mutation', markAchievementCelebrated: boolean };

export type DeleteChallengeMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteChallengeMutation = { __typename?: 'Mutation', deleteChallenge: boolean };

export type UpdateChallengeMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateChallengeInput;
}>;


export type UpdateChallengeMutation = { __typename?: 'Mutation', updateChallenge:
    | { __typename?: 'ExternalChallenge', id: string }
    | { __typename?: 'PluginChallenge', id: string }
    | { __typename?: 'QuizChallenge', id: string }
    | { __typename?: 'SimpleChallenge', id: string }
   };

export type CreateChallengeMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  eventId?: InputMaybe<Scalars['ID']['input']>;
  input: CreateChallengeInput;
}>;


export type CreateChallengeMutation = { __typename?: 'Mutation', createChallenge:
    | { __typename?: 'ExternalChallenge', id: string }
    | { __typename?: 'PluginChallenge', id: string }
    | { __typename?: 'QuizChallenge', id: string }
    | { __typename?: 'SimpleChallenge', id: string }
   };

export type BulkEnrollUsersInChallengeMutationVariables = Exact<{
  challengeId: Scalars['ID']['input'];
  target: EnrollmentTargetInput;
}>;


export type BulkEnrollUsersInChallengeMutation = { __typename?: 'Mutation', bulkEnrollUsersInChallenge: Array<
    | { __typename?: 'ExternalChallenge', id: string }
    | { __typename?: 'PluginChallenge', id: string }
    | { __typename?: 'QuizChallenge', id: string }
    | { __typename?: 'SimpleChallenge', id: string }
  > };

export type EnrollInChallengeMutationVariables = Exact<{
  challengeId: Scalars['ID']['input'];
}>;


export type EnrollInChallengeMutation = { __typename?: 'Mutation', enrollInChallenge:
    | { __typename?: 'ExternalChallenge', id: string, userEnrolledAt?: any | null }
    | { __typename?: 'PluginChallenge', id: string, userEnrolledAt?: any | null }
    | { __typename?: 'QuizChallenge', id: string, userEnrolledAt?: any | null }
    | { __typename?: 'SimpleChallenge', id: string, userEnrolledAt?: any | null }
   };

export type AcceptConsentMutationVariables = Exact<{
  consentId: Scalars['ID']['input'];
}>;


export type AcceptConsentMutation = { __typename?: 'Mutation', acceptConsent: { __typename?: 'UserConsent', id: string, action: ConsentAction, actionDate: any } };

export type RejectConsentMutationVariables = Exact<{
  consentId: Scalars['ID']['input'];
}>;


export type RejectConsentMutation = { __typename?: 'Mutation', rejectConsent: { __typename?: 'UserConsent', id: string, action: ConsentAction, actionDate: any } };

export type CreateConsentMutationVariables = Exact<{
  key: Scalars['String']['input'];
  title: Scalars['String']['input'];
  shortText?: InputMaybe<Scalars['String']['input']>;
  body: Scalars['String']['input'];
  url?: InputMaybe<Scalars['String']['input']>;
  publishedAt?: InputMaybe<Scalars['DateTime']['input']>;
  isRemote?: InputMaybe<Scalars['Boolean']['input']>;
  isRequired?: InputMaybe<Scalars['Boolean']['input']>;
  managedBy?: InputMaybe<Scalars['String']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type CreateConsentMutation = { __typename?: 'Mutation', createConsent: { __typename?: 'Consent', id: string, key: string, version: number, title: string } };

export type UpdateConsentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  title?: InputMaybe<Scalars['String']['input']>;
  shortText?: InputMaybe<Scalars['String']['input']>;
  body?: InputMaybe<Scalars['String']['input']>;
  url?: InputMaybe<Scalars['String']['input']>;
  publishedAt?: InputMaybe<Scalars['DateTime']['input']>;
  managedBy?: InputMaybe<Scalars['String']['input']>;
  isRequired?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type UpdateConsentMutation = { __typename?: 'Mutation', updateConsent: { __typename?: 'Consent', id: string, key: string, version: number, title: string } };

export type ArchiveConsentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type ArchiveConsentMutation = { __typename?: 'Mutation', archiveConsent: { __typename?: 'Consent', id: string, archivedAt?: any | null } };

export type UnarchiveConsentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type UnarchiveConsentMutation = { __typename?: 'Mutation', unarchiveConsent: { __typename?: 'Consent', id: string, archivedAt?: any | null } };

export type DeleteEventMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteEventMutation = { __typename?: 'Mutation', deleteEvent: boolean };

export type UpdateEventMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateEventInput;
}>;


export type UpdateEventMutation = { __typename?: 'Mutation', updateEvent: { __typename?: 'Event', id: string } };

export type CreateEventMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  input: CreateEventInput;
}>;


export type CreateEventMutation = { __typename?: 'Mutation', createEvent: { __typename?: 'Event', id: string } };

export type CreateExternalLinkMutationVariables = Exact<{
  input: CreateExternalLinkInput;
}>;


export type CreateExternalLinkMutation = { __typename?: 'Mutation', createExternalLink: { __typename?: 'ExternalLink', id: string } };

export type UpdateExternalLinkMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateExternalLinkInput;
}>;


export type UpdateExternalLinkMutation = { __typename?: 'Mutation', updateExternalLink: { __typename?: 'ExternalLink', id: string } };

export type DeleteExternalLinkMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteExternalLinkMutation = { __typename?: 'Mutation', deleteExternalLink: boolean };

export type ReorderExternalLinksMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  linkIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type ReorderExternalLinksMutation = { __typename?: 'Mutation', reorderExternalLinks: Array<{ __typename?: 'ExternalLink', id: string }> };

export type SubmitFeedbackMutationVariables = Exact<{
  input: SubmitFeedbackInput;
}>;


export type SubmitFeedbackMutation = { __typename?: 'Mutation', submitFeedback: { __typename?: 'UserFeedback', id: string } };

export type DeleteFeedbackMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteFeedbackMutation = { __typename?: 'Mutation', deleteFeedback: boolean };

export type ForwardFeedbackToDeskMutationVariables = Exact<{
  feedbackId: Scalars['ID']['input'];
  destination: ForwardDestination;
}>;


export type ForwardFeedbackToDeskMutation = { __typename?: 'Mutation', forwardFeedbackToDesk: boolean };

export type MarkFeedbackHandledMutationVariables = Exact<{
  feedbackId: Scalars['ID']['input'];
}>;


export type MarkFeedbackHandledMutation = { __typename?: 'Mutation', markFeedbackHandled: { __typename?: 'UserFeedback', id: string, handledAt?: any | null } };

export type CreateLeaderboardConfigMutationVariables = Exact<{
  input: CreateLeaderboardConfigInput;
}>;


export type CreateLeaderboardConfigMutation = { __typename?: 'Mutation', createLeaderboardConfig: { __typename?: 'LeaderboardConfig', id: string } };

export type UpdateLeaderboardConfigMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateLeaderboardConfigInput;
}>;


export type UpdateLeaderboardConfigMutation = { __typename?: 'Mutation', updateLeaderboardConfig: { __typename?: 'LeaderboardConfig', id: string, name: string, entityType: LeaderboardEntityType, limitMode: LeaderboardLimitMode, maxEntries?: number | null, sortOrder: number, isActive: boolean, event?: { __typename?: 'Event', id: string, name: string } | null, filter?: { __typename?: 'LeaderboardFilterView', myChurch?: boolean | null, myTeam?: boolean | null, mySuperTeam?: boolean | null, minScore?: number | null, maxScore?: number | null, churchId?: string | null, country?: string | null, churchCategory?: ChurchCategory | null, gender?: Gender | null, teamId?: string | null, superTeamId?: string | null, ageRange?: { __typename?: 'AgeRange', min: number, max: number } | null } | null } };

export type DeleteLeaderboardConfigMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteLeaderboardConfigMutation = { __typename?: 'Mutation', deleteLeaderboardConfig: boolean };

export type CreateProjectMutationVariables = Exact<{
  input: CreateProjectInput;
}>;


export type CreateProjectMutation = { __typename?: 'Mutation', createProject: { __typename?: 'Project', id: string } };

export type UpdateProjectMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateProjectInput;
}>;


export type UpdateProjectMutation = { __typename?: 'Mutation', updateProject: { __typename?: 'Project', id: string } };

export type DeleteProjectMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteProjectMutation = { __typename?: 'Mutation', deleteProject: boolean };

export type RegisterPushSubscriptionMutationVariables = Exact<{
  input: RegisterPushSubscriptionInput;
}>;


export type RegisterPushSubscriptionMutation = { __typename?: 'Mutation', registerPushSubscription: { __typename?: 'PushSubscription', id: string, createdAt: any } };

export type UnregisterPushSubscriptionMutationVariables = Exact<{
  endpoint: Scalars['String']['input'];
}>;


export type UnregisterPushSubscriptionMutation = { __typename?: 'Mutation', unregisterPushSubscription: boolean };

export type CreateQuizMutationVariables = Exact<{
  input: CreateQuizInput;
}>;


export type CreateQuizMutation = { __typename?: 'Mutation', createQuiz: { __typename?: 'Quiz', id: string, name: string } };

export type UpdateQuizMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateQuizInput;
}>;


export type UpdateQuizMutation = { __typename?: 'Mutation', updateQuiz: { __typename?: 'Quiz', id: string, name: string } };

export type AddQuizQuestionMutationVariables = Exact<{
  quizId: Scalars['ID']['input'];
  input: CreateQuizQuestionInput;
}>;


export type AddQuizQuestionMutation = { __typename?: 'Mutation', addQuizQuestion:
    | { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
   };

export type UpdateQuizQuestionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateQuizQuestionInput;
}>;


export type UpdateQuizQuestionMutation = { __typename?: 'Mutation', updateQuizQuestion:
    | { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
   };

export type DeleteQuizQuestionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteQuizQuestionMutation = { __typename?: 'Mutation', deleteQuizQuestion: boolean };

export type UpdateQuizSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateQuizSessionInput;
}>;


export type UpdateQuizSessionMutation = { __typename?: 'Mutation', updateQuizSession: { __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, accessCount: number, createdBy: { __typename?: 'User', id: string, name: string } } };

export type DeleteQuizSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteQuizSessionMutation = { __typename?: 'Mutation', deleteQuizSession: boolean };

export type CreateQuizSessionMutationVariables = Exact<{
  input: CreateQuizSessionInput;
}>;


export type CreateQuizSessionMutation = { __typename?: 'Mutation', createQuizSession: { __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, quiz: { __typename?: 'Quiz', id: string, name: string } } };

export type OpenQuizSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type OpenQuizSessionMutation = { __typename?: 'Mutation', openQuizSession: { __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, accessCount: number, quiz: { __typename?: 'Quiz', id: string, name: string }, createdBy: { __typename?: 'User', id: string, name: string } } };

export type GrantQuizSessionAccessMutationVariables = Exact<{
  input: GrantQuizSessionAccessInput;
}>;


export type GrantQuizSessionAccessMutation = { __typename?: 'Mutation', grantQuizSessionAccess: number };

export type GrantQuizSessionAccessAsyncMutationVariables = Exact<{
  input: GrantQuizSessionAccessInput;
}>;


export type GrantQuizSessionAccessAsyncMutation = { __typename?: 'Mutation', grantQuizSessionAccessAsync: { __typename?: 'BulkJob', id: string, operationType: string, status: BulkJobStatus, totalCount: number, successCount: number, errorMessage?: string | null } };

export type LockQuizSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type LockQuizSessionMutation = { __typename?: 'Mutation', lockQuizSession: { __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, accessCount: number, quiz: { __typename?: 'Quiz', id: string, name: string }, createdBy: { __typename?: 'User', id: string, name: string } } };

export type ReopenQuizSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type ReopenQuizSessionMutation = { __typename?: 'Mutation', reopenQuizSession: { __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, accessCount: number, quiz: { __typename?: 'Quiz', id: string, name: string }, createdBy: { __typename?: 'User', id: string, name: string } } };

export type FinishQuizSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type FinishQuizSessionMutation = { __typename?: 'Mutation', finishQuizSession: { __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, accessCount: number, quiz: { __typename?: 'Quiz', id: string, name: string }, createdBy: { __typename?: 'User', id: string, name: string } } };

export type StartQuizSessionMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type StartQuizSessionMutation = { __typename?: 'Mutation', startQuizSession: { __typename?: 'QuizSubmission', id: string, startedAt: any, expiresAt?: any | null, isExpired: boolean, questionOrder: Array<string>, orderedQuestions: Array<
      | { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
    >, quiz: { __typename?: 'Quiz', id: string, name: string, timeoutSeconds?: number | null } } };

export type SubmitQuizAnswerMutationVariables = Exact<{
  submissionId: Scalars['ID']['input'];
  input: SubmitQuizAnswerInput;
}>;


export type SubmitQuizAnswerMutation = { __typename?: 'Mutation', submitQuizAnswer:
    | { __typename: 'FreeTextResponse', textResponse: string, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, isCorrect?: boolean | null, question:
        | { __typename?: 'FreeTextQuestion', id: string }
        | { __typename?: 'JsonQuestion', id: string }
        | { __typename?: 'MapPinQuestion', id: string }
        | { __typename?: 'NumberQuestion', id: string }
        | { __typename?: 'OrderingQuestion', id: string }
        | { __typename?: 'PredefinedQuestion', id: string }
       }
    | { __typename: 'JsonResponse', id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, isCorrect?: boolean | null, question:
        | { __typename?: 'FreeTextQuestion', id: string }
        | { __typename?: 'JsonQuestion', id: string }
        | { __typename?: 'MapPinQuestion', id: string }
        | { __typename?: 'NumberQuestion', id: string }
        | { __typename?: 'OrderingQuestion', id: string }
        | { __typename?: 'PredefinedQuestion', id: string }
       }
    | { __typename: 'MapPinResponse', distance?: number | null, pointsEarned?: number | null, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, isCorrect?: boolean | null, submittedPosition: { __typename?: 'MapPoint', x: number, y: number }, question:
        | { __typename?: 'FreeTextQuestion', id: string }
        | { __typename?: 'JsonQuestion', id: string }
        | { __typename?: 'MapPinQuestion', id: string }
        | { __typename?: 'NumberQuestion', id: string }
        | { __typename?: 'OrderingQuestion', id: string }
        | { __typename?: 'PredefinedQuestion', id: string }
       }
    | { __typename: 'NumberResponse', numberResponse: number, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, isCorrect?: boolean | null, question:
        | { __typename?: 'FreeTextQuestion', id: string }
        | { __typename?: 'JsonQuestion', id: string }
        | { __typename?: 'MapPinQuestion', id: string }
        | { __typename?: 'NumberQuestion', id: string }
        | { __typename?: 'OrderingQuestion', id: string }
        | { __typename?: 'PredefinedQuestion', id: string }
       }
    | { __typename: 'OrderingResponse', submittedOrder: Array<string>, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, isCorrect?: boolean | null, question:
        | { __typename?: 'FreeTextQuestion', id: string }
        | { __typename?: 'JsonQuestion', id: string }
        | { __typename?: 'MapPinQuestion', id: string }
        | { __typename?: 'NumberQuestion', id: string }
        | { __typename?: 'OrderingQuestion', id: string }
        | { __typename?: 'PredefinedQuestion', id: string }
       }
    | { __typename: 'PredefinedResponse', selectedAnswerIds: Array<string>, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, isCorrect?: boolean | null, selectedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, isCorrect?: boolean | null }>, question:
        | { __typename?: 'FreeTextQuestion', id: string }
        | { __typename?: 'JsonQuestion', id: string }
        | { __typename?: 'MapPinQuestion', id: string }
        | { __typename?: 'NumberQuestion', id: string }
        | { __typename?: 'OrderingQuestion', id: string }
        | { __typename?: 'PredefinedQuestion', id: string }
       }
   };

export type UpdateQuizAnswerMutationVariables = Exact<{
  responseId: Scalars['ID']['input'];
  input: UpdateQuizAnswerInput;
}>;


export type UpdateQuizAnswerMutation = { __typename?: 'Mutation', updateQuizAnswer:
    | { __typename: 'FreeTextResponse', id: string, betAmount?: number | null, isCorrect?: boolean | null }
    | { __typename: 'JsonResponse', id: string, betAmount?: number | null, isCorrect?: boolean | null }
    | { __typename: 'MapPinResponse', distance?: number | null, pointsEarned?: number | null, id: string, betAmount?: number | null, isCorrect?: boolean | null, submittedPosition: { __typename?: 'MapPoint', x: number, y: number } }
    | { __typename: 'NumberResponse', id: string, betAmount?: number | null, isCorrect?: boolean | null }
    | { __typename: 'OrderingResponse', submittedOrder: Array<string>, id: string, betAmount?: number | null, isCorrect?: boolean | null }
    | { __typename: 'PredefinedResponse', id: string, betAmount?: number | null, isCorrect?: boolean | null }
   };

export type FinalizeQuizMutationVariables = Exact<{
  submissionId: Scalars['ID']['input'];
}>;


export type FinalizeQuizMutation = { __typename?: 'Mutation', finalizeQuiz: { __typename?: 'QuizSubmission', id: string, completedAt?: any | null, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null } };

export type AssignRoleMutationVariables = Exact<{
  input: AssignRoleInput;
}>;


export type AssignRoleMutation = { __typename?: 'Mutation', assignRole: { __typename?: 'UserRole', id: string, role: RoleType, scope?: { __typename?: 'RoleScope', id: string, type: ScopeType } | null } };

export type RevokeRoleMutationVariables = Exact<{
  input: RevokeRoleInput;
}>;


export type RevokeRoleMutation = { __typename?: 'Mutation', revokeRole: boolean };

export type CreateSuperTeamMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  input: CreateSuperTeamInput;
}>;


export type CreateSuperTeamMutation = { __typename?: 'Mutation', createSuperTeam: { __typename?: 'SuperTeam', id: string } };

export type UpdateSuperTeamMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateSuperTeamInput;
}>;


export type UpdateSuperTeamMutation = { __typename?: 'Mutation', updateSuperTeam: { __typename?: 'SuperTeam', id: string } };

export type DeleteSuperTeamMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteSuperTeamMutation = { __typename?: 'Mutation', deleteSuperTeam: boolean };

export type AssignTeamsToSuperTeamMutationVariables = Exact<{
  superTeamId: Scalars['ID']['input'];
  teamIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type AssignTeamsToSuperTeamMutation = { __typename?: 'Mutation', assignTeamsToSuperTeam: { __typename?: 'SuperTeam', id: string } };

export type CreateTeamMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  input: CreateTeamInput;
}>;


export type CreateTeamMutation = { __typename?: 'Mutation', createTeam: { __typename?: 'Team', id: string } };

export type UpdateTeamMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateTeamInput;
}>;


export type UpdateTeamMutation = { __typename?: 'Mutation', updateTeam: { __typename?: 'Team', id: string } };

export type DeleteTeamMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteTeamMutation = { __typename?: 'Mutation', deleteTeam: boolean };

export type AddTeamMembersMutationVariables = Exact<{
  teamId: Scalars['ID']['input'];
  userIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
  force?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type AddTeamMembersMutation = { __typename?: 'Mutation', addTeamMembers: { __typename?: 'Team', id: string } };

export type RemoveTeamMembersMutationVariables = Exact<{
  teamId: Scalars['ID']['input'];
  userIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type RemoveTeamMembersMutation = { __typename?: 'Mutation', removeTeamMembers: { __typename?: 'Team', id: string } };

export type RegenerateJoinCodeMutationVariables = Exact<{
  teamId: Scalars['ID']['input'];
}>;


export type RegenerateJoinCodeMutation = { __typename?: 'Mutation', regenerateJoinCode: { __typename?: 'Team', id: string, joinCode: string } };

export type AssignTeamLeadMutationVariables = Exact<{
  teamId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
}>;


export type AssignTeamLeadMutation = { __typename?: 'Mutation', assignTeamLead: { __typename?: 'Team', id: string } };

export type AdminExternalContentsQueryVariables = Exact<{
  filter: ExternalContentFilter;
  sortBy?: InputMaybe<ExternalContentSortBy>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminExternalContentsQuery = { __typename?: 'Query', externalContents: { __typename?: 'ExternalContentConnection', edges: Array<{ __typename?: 'ExternalContentEdge', node: { __typename?: 'ExternalContent', id: string, planId: string, taskId: string, contentId?: string | null, contentType: ExternalContentType, publishedAt?: any | null, source: string, title?: string | null, translations: Array<{ __typename?: 'ExternalContentTranslation', languageCode: string, title?: string | null }> } }>, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, endCursor?: string | null } } };

export type AdminProjectQuizzesQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectQuizzesQuery = { __typename?: 'Query', quizzes: { __typename?: 'QuizConnection', edges: Array<{ __typename?: 'QuizEdge', node: { __typename?: 'Quiz', id: string, name: string } }> } };

export type BulkJobQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type BulkJobQuery = { __typename?: 'Query', bulkJob?: { __typename?: 'BulkJob', id: string, status: BulkJobStatus, totalCount: number, successCount: number, failureCount: number, errorMessage?: string | null } | null };

export type ConsentGateQueryVariables = Exact<{ [key: string]: never; }>;


export type ConsentGateQuery = { __typename?: 'Query', me: { __typename?: 'User', consentStatus: { __typename?: 'ConsentStatus', pendingConsents: Array<{ __typename?: 'Consent', id: string, isRequired: boolean, managementType: ConsentManagementType }>, rejectedConsents: Array<{ __typename?: 'UserConsent', id: string, consent: { __typename?: 'Consent', id: string, isRequired: boolean, managementType: ConsentManagementType } }> } } };

export type GetFirebaseTokenQueryVariables = Exact<{ [key: string]: never; }>;


export type GetFirebaseTokenQuery = { __typename?: 'Query', firebaseToken: { __typename?: 'FirebaseTokenResponse', token: string, expiresIn: number } };

export type ChallengePageQueryVariables = Exact<{
  challengeId: Scalars['ID']['input'];
}>;


export type ChallengePageQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', myPoints: number }, challenge:
    | { __typename: 'ExternalChallenge', url: string, id: string, name: string, description: any, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userEnrolledAt?: any | null, userCompletedAt?: any | null }
    | { __typename: 'PluginChallenge', pluginChallengeId: string, id: string, name: string, description: any, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userEnrolledAt?: any | null, userCompletedAt?: any | null }
    | { __typename: 'QuizChallenge', id: string, name: string, description: any, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userEnrolledAt?: any | null, userCompletedAt?: any | null, quiz: { __typename?: 'Quiz', id: string, name: string, description: string, timeoutSeconds?: number | null, randomizeQuestions: boolean, revealCorrectAnswers: boolean, allowRetakes: boolean, completionPoints: number, endTime?: any | null, userCanStart: boolean, userAvailableBetPoints?: number | null, userActiveSubmission?: { __typename?: 'QuizSubmission', id: string } | null, userActiveSession?: { __typename?: 'QuizSession', id: string, state: QuizSessionState } | null, userSubmissions: Array<{ __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null, orderedQuestions: Array<
            | { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
            | { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
            | { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
            | { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
            | { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
            | { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, bettingEnabled: boolean, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
          >, responses: Array<
            | { __typename: 'FreeTextResponse', textResponse: string, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, pointsEarned?: number | null, isCorrect?: boolean | null, settledBetMultiplier?: number | null, question:
                | { __typename?: 'FreeTextQuestion', id: string }
                | { __typename?: 'JsonQuestion', id: string }
                | { __typename?: 'MapPinQuestion', id: string }
                | { __typename?: 'NumberQuestion', id: string }
                | { __typename?: 'OrderingQuestion', id: string }
                | { __typename?: 'PredefinedQuestion', id: string }
               }
            | { __typename: 'JsonResponse', jsonResponse: any, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, pointsEarned?: number | null, isCorrect?: boolean | null, settledBetMultiplier?: number | null, question:
                | { __typename?: 'FreeTextQuestion', id: string }
                | { __typename?: 'JsonQuestion', id: string }
                | { __typename?: 'MapPinQuestion', id: string }
                | { __typename?: 'NumberQuestion', id: string }
                | { __typename?: 'OrderingQuestion', id: string }
                | { __typename?: 'PredefinedQuestion', id: string }
               }
            | { __typename: 'MapPinResponse', distance?: number | null, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, pointsEarned?: number | null, isCorrect?: boolean | null, settledBetMultiplier?: number | null, submittedPosition: { __typename?: 'MapPoint', x: number, y: number }, question:
                | { __typename?: 'FreeTextQuestion', id: string }
                | { __typename?: 'JsonQuestion', id: string }
                | { __typename?: 'MapPinQuestion', id: string }
                | { __typename?: 'NumberQuestion', id: string }
                | { __typename?: 'OrderingQuestion', id: string }
                | { __typename?: 'PredefinedQuestion', id: string }
               }
            | { __typename: 'NumberResponse', numberResponse: number, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, pointsEarned?: number | null, isCorrect?: boolean | null, settledBetMultiplier?: number | null, question:
                | { __typename?: 'FreeTextQuestion', id: string }
                | { __typename?: 'JsonQuestion', id: string }
                | { __typename?: 'MapPinQuestion', id: string }
                | { __typename?: 'NumberQuestion', id: string }
                | { __typename?: 'OrderingQuestion', id: string }
                | { __typename?: 'PredefinedQuestion', id: string }
               }
            | { __typename: 'OrderingResponse', submittedOrder: Array<string>, id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, pointsEarned?: number | null, isCorrect?: boolean | null, settledBetMultiplier?: number | null, question:
                | { __typename?: 'FreeTextQuestion', id: string }
                | { __typename?: 'JsonQuestion', id: string }
                | { __typename?: 'MapPinQuestion', id: string }
                | { __typename?: 'NumberQuestion', id: string }
                | { __typename?: 'OrderingQuestion', id: string }
                | { __typename?: 'PredefinedQuestion', id: string }
               }
            | { __typename: 'PredefinedResponse', id: string, answeredAt?: any | null, timeSpentSeconds?: number | null, betAmount?: number | null, pointsEarned?: number | null, isCorrect?: boolean | null, settledBetMultiplier?: number | null, selectedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, answerOrder: number, isCorrect?: boolean | null }>, question:
                | { __typename?: 'FreeTextQuestion', id: string }
                | { __typename?: 'JsonQuestion', id: string }
                | { __typename?: 'MapPinQuestion', id: string }
                | { __typename?: 'NumberQuestion', id: string }
                | { __typename?: 'OrderingQuestion', id: string }
                | { __typename?: 'PredefinedQuestion', id: string }
               }
          > }> } }
    | { __typename: 'SimpleChallenge', allowSelfCompletion: boolean, id: string, name: string, description: any, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userEnrolledAt?: any | null, userCompletedAt?: any | null }
   };

export type ActiveChallengesPageQueryVariables = Exact<{ [key: string]: never; }>;


export type ActiveChallengesPageQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', myTeam?: { __typename?: 'Team', joinCode: string } | null, activeChallenges: Array<
      | { __typename: 'ExternalChallenge', url: string, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'PluginChallenge', id: string, name: string, description: any, buttonText?: string | null, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'QuizChallenge', id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, quiz: { __typename?: 'Quiz', timeoutSeconds?: number | null, randomizeQuestions: boolean, revealCorrectAnswers: boolean, allowRetakes: boolean, completionPoints: number, endTime?: any | null, userCanStart: boolean, userActiveSubmission?: { __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, autoSubmitted: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null } | null, userActiveSession?: { __typename?: 'QuizSession', id: string, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, userHasAccess: boolean } | null, userSubmissions: Array<{ __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, autoSubmitted: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null }> }, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'SimpleChallenge', allowSelfCompletion: boolean, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
    > } };

export type CompletedChallengesPageQueryVariables = Exact<{ [key: string]: never; }>;


export type CompletedChallengesPageQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', completedChallenges: Array<
      | { __typename: 'ExternalChallenge', url: string, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'PluginChallenge', id: string, name: string, description: any, buttonText?: string | null, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'QuizChallenge', id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, quiz: { __typename?: 'Quiz', timeoutSeconds?: number | null, randomizeQuestions: boolean, revealCorrectAnswers: boolean, allowRetakes: boolean, completionPoints: number, endTime?: any | null, userCanStart: boolean, userActiveSubmission?: { __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, autoSubmitted: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null } | null, userActiveSession?: { __typename?: 'QuizSession', id: string, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, userHasAccess: boolean } | null, userSubmissions: Array<{ __typename?: 'QuizSubmission', id: string, startedAt: any, completedAt?: any | null, expiresAt?: any | null, isExpired: boolean, autoSubmitted: boolean, score?: number | null, maxScore?: number | null, scorePercentage?: number | null, pointsAwarded?: number | null }> }, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
      | { __typename: 'SimpleChallenge', allowSelfCompletion: boolean, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, requiresTeamMembership: boolean, requiresSuperTeamMembership: boolean, userCompletedAt?: any | null, userEnrolledAt?: any | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
    > } };

export type ProfilePageQueryVariables = Exact<{
  ageFilter?: InputMaybe<LeaderboardFilter>;
}>;


export type ProfilePageQuery = { __typename?: 'Query', me: { __typename?: 'User', id: string, name: string, consentStatus: { __typename?: 'ConsentStatus', pendingConsents: Array<{ __typename: 'Consent', id: string, key: string, version: number, title: string, shortText: string, url?: string | null, managementType: ConsentManagementType, managedBy?: string | null, isRequired: boolean, body: { __typename?: 'MarkdownText', html: string } }> } }, myCurrentProject: { __typename?: 'Project', id: string, name: string, infoMessageStart?: any | null, infoMessageEnd?: any | null, myPoints: number, infoMessage?: { __typename?: 'MarkdownText', markdown: string, html: string } | null, branding: { __typename?: 'Branding', rounding: number, logoImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, bannerImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } }, achievements: Array<
      | { __typename: 'ContentAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'QuizAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'QuizCountAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'SimpleAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'StreakAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
    >, externalLinks: Array<{ __typename?: 'ExternalLink', id: string, title: string, description?: string | null, url: string, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }>, leaderboard: { __typename?: 'LeaderboardConnection', me?: { __typename?: 'LeaderboardEntry', rank?: number | null } | null }, myTeam?: { __typename?: 'Team', superTeam?: { __typename?: 'SuperTeam', id: string, name: string, color?: string | null, image?: { __typename?: 'Image', url: string, blurhash?: string | null } | null } | null } | null } };

export type ArchiveProjectFieldsFragment = { __typename?: 'Project', id: string, name: string, startDate: any, archivedAt?: boolean | null, achievements: Array<
    | { __typename: 'ContentAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
    | { __typename: 'QuizAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
    | { __typename: 'QuizCountAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
    | { __typename: 'SimpleAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
    | { __typename: 'StreakAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
  > };

export type ProjectArchiveQueryVariables = Exact<{ [key: string]: never; }>;


export type ProjectArchiveQuery = { __typename?: 'Query', me: { __typename?: 'User', id: string, projects: Array<{ __typename?: 'Project', id: string, name: string, startDate: any, archivedAt?: boolean | null, achievements: Array<
        | { __typename: 'ContentAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename: 'QuizAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename: 'QuizCountAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename: 'SimpleAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename: 'StreakAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      > }> }, myCurrentProject: { __typename?: 'Project', id: string, name: string, startDate: any, archivedAt?: boolean | null, achievements: Array<
      | { __typename: 'ContentAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'QuizAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'QuizCountAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'SimpleAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
      | { __typename: 'StreakAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, hidden: boolean, achievedAt?: any | null, celebratedAt?: any | null, points: number, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
    > } };

export type ConsentsPageQueryVariables = Exact<{ [key: string]: never; }>;


export type ConsentsPageQuery = { __typename?: 'Query', me: { __typename?: 'User', consentStatus: { __typename?: 'ConsentStatus', pendingConsents: Array<{ __typename: 'Consent', id: string, key: string, version: number, title: string, shortText: string, publishedAt?: any | null, managedBy?: string | null, managementType: ConsentManagementType, isRequired: boolean, url?: string | null, body: { __typename?: 'MarkdownText', html: string } }>, acceptedConsents: Array<{ __typename: 'UserConsent', id: string, action: ConsentAction, actionDate: any, consent: { __typename?: 'Consent', id: string, title: string, shortText: string, managedBy?: string | null, managementType: ConsentManagementType, isRequired: boolean, url?: string | null, body: { __typename?: 'MarkdownText', html: string } } }>, rejectedConsents: Array<{ __typename: 'UserConsent', id: string, action: ConsentAction, actionDate: any, consent: { __typename?: 'Consent', id: string, title: string, shortText: string, managedBy?: string | null, managementType: ConsentManagementType, isRequired: boolean, url?: string | null, body: { __typename?: 'MarkdownText', html: string } } }> } } };

export type StandingsPageQueryVariables = Exact<{ [key: string]: never; }>;


export type StandingsPageQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', id: string, myTeam?: { __typename?: 'Team', id: string } | null, leaderboards: Array<{ __typename?: 'LeaderboardConfig', id: string, name: string, leaderboard: { __typename?: 'LeaderboardConnection', totalCount: number, edges: Array<{ __typename?: 'LeaderboardEdge', node: { __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> } }>, me?: { __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> } | null, nearestChurchRivals: Array<{ __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> }> } }> } };

export type StandingsUnitPageQueryVariables = Exact<{ [key: string]: never; }>;


export type StandingsUnitPageQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', id: string, myTeam?: { __typename?: 'Team', id: string, name: string, memberLeaderboard: Array<{ __typename?: 'LeaderboardEntry', id: string, name: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> }>, superTeam?: { __typename?: 'SuperTeam', id: string, name: string, color?: string | null, image?: { __typename?: 'Image', url: string, blurhash?: string | null } | null } | null } | null } };

export type VapidPublicKeyQueryVariables = Exact<{ [key: string]: never; }>;


export type VapidPublicKeyQuery = { __typename?: 'Query', vapidPublicKey: string };

export type AdminQuizSessionsQueryVariables = Exact<{
  quizId: Scalars['ID']['input'];
  state?: InputMaybe<QuizSessionState>;
}>;


export type AdminQuizSessionsQuery = { __typename?: 'Query', quizSessions: Array<{ __typename?: 'QuizSession', id: string, name?: string | null, state: QuizSessionState, openAt?: any | null, lockAt?: any | null, finishAt?: any | null, createdAt: any, accessCount: number, submissionCount: number, createdBy: { __typename?: 'User', id: string, name: string } }> };

export type QuizDetailsQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type QuizDetailsQuery = { __typename?: 'Query', quiz: { __typename?: 'Quiz', id: string, name: string, challenge:
      | { __typename?: 'ExternalChallenge', id: string }
      | { __typename?: 'PluginChallenge', id: string }
      | { __typename?: 'QuizChallenge', id: string }
      | { __typename?: 'SimpleChallenge', id: string }
    , project: { __typename?: 'Project', id: string } } };

export type AdminExternalContentEventsQueryVariables = Exact<{
  userId: Scalars['ID']['input'];
  externalContentId: Scalars['ID']['input'];
}>;


export type AdminExternalContentEventsQuery = { __typename?: 'Query', adminExternalContentEvents: Array<{ __typename?: 'AdminExternalContentEvent', id: string, taskId: string, planId: string, source: string, receivedAt: any, consumedAt?: any | null, contentProgress?: number | null }> };

export type AdminGdprErasurePreviewQueryVariables = Exact<{
  target: GdprErasureTarget;
}>;


export type AdminGdprErasurePreviewQuery = { __typename?: 'Query', gdprErasurePreview: { __typename?: 'GdprErasurePreview', userId?: string | null, membersId?: string | null, personUuid?: string | null, name?: string | null, alreadyErasedAt?: any | null, counts: { __typename?: 'GdprErasureCounts', scoreEntries: number, totalPoints: number, achievements: number, challengeRecords: number, memberships: number, progressRecords: number, quizRecords: number, consentRecords: number, feedback: number, pushRecords: number, authSessions: number, roles: number, contentEvents: number, pendingConsentEvents: number, webhookLogs: number } } };

export type AdminGdprEraseUserMutationVariables = Exact<{
  input: GdprEraseUserInput;
}>;


export type AdminGdprEraseUserMutation = { __typename?: 'Mutation', gdprEraseUser: { __typename?: 'GdprErasureResult', erasureId: string, userId?: string | null } };

export type AdminProjectSwitcherQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminProjectSwitcherQuery = { __typename?: 'Query', projects: { __typename?: 'ProjectConnection', edges: Array<{ __typename?: 'ProjectEdge', node: { __typename?: 'Project', id: string, name: string, startDate: any, endDate: any, branding: { __typename?: 'Branding', logoImage?: { __typename?: 'Image', url: string } | null } } }> }, currentProject: { __typename?: 'Project', id: string } };

export type AdminUserPickerSearchQueryVariables = Exact<{
  query?: InputMaybe<Scalars['String']['input']>;
  projectId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type AdminUserPickerSearchQuery = { __typename?: 'Query', users: { __typename?: 'UserConnection', edges: Array<{ __typename?: 'UserEdge', node: { __typename?: 'User', id: string, name: string, image?: { __typename?: 'Image', url: string } | null, church: { __typename?: 'Church', id: string, name: string } } }> } };

export type AdminUserPickerSelectedQueryVariables = Exact<{
  ids?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
}>;


export type AdminUserPickerSelectedQuery = { __typename?: 'Query', users: { __typename?: 'UserConnection', edges: Array<{ __typename?: 'UserEdge', node: { __typename?: 'User', id: string, name: string, image?: { __typename?: 'Image', url: string } | null, church: { __typename?: 'Church', id: string, name: string } } }> } };

export type AdminLeaderboardConfigFormOptionsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminLeaderboardConfigFormOptionsQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string }, teams: { __typename?: 'TeamConnection', edges: Array<{ __typename?: 'TeamEdge', node: { __typename?: 'Team', id: string, name: string } }> }, superteams: { __typename?: 'SuperTeamConnection', edges: Array<{ __typename?: 'SuperTeamEdge', node: { __typename?: 'SuperTeam', id: string, name: string } }> }, churches: { __typename?: 'ChurchConnection', edges: Array<{ __typename?: 'ChurchEdge', node: { __typename?: 'Church', id: string, name: string } }> } };

export type AdminLeaderboardPreviewQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminLeaderboardPreviewQuery = { __typename?: 'Query', leaderboardConfig: { __typename?: 'LeaderboardConfig', id: string, name: string, leaderboard: { __typename?: 'LeaderboardConnection', totalCount: number, edges: Array<{ __typename?: 'LeaderboardEdge', node: { __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> } }>, me?: { __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> } | null, nearestChurchRivals: Array<{ __typename?: 'LeaderboardEntry', id: string, name: string, description: string, score: number, rank?: number | null, tags: Array<LeaderboardEntryTag> }> } } };

export type AdminUsersToAddToProjectCountQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
  target: AddUsersToProjectTargetInput;
}>;


export type AdminUsersToAddToProjectCountQuery = { __typename?: 'Query', usersToAddToProjectCount: number };

export type AddUsersToProjectMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
  target: AddUsersToProjectTargetInput;
}>;


export type AddUsersToProjectMutation = { __typename?: 'Mutation', addUsersToProjectAsync: { __typename?: 'BulkJob', id: string, status: BulkJobStatus, totalCount: number, successCount: number, failureCount: number, errorMessage?: string | null } };

export type AdminProjectEngagementQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectEngagementQuery = { __typename?: 'Query', challenges: { __typename?: 'ChallengeConnection', edges: Array<{ __typename?: 'ChallengeEdge', node:
        | { __typename?: 'ExternalChallenge', id: string, name: string, completionCount: number }
        | { __typename?: 'PluginChallenge', id: string, name: string, completionCount: number }
        | { __typename?: 'QuizChallenge', id: string, name: string, completionCount: number }
        | { __typename?: 'SimpleChallenge', id: string, name: string, completionCount: number }
       }> }, achievements: { __typename?: 'AchievementConnection', edges: Array<{ __typename?: 'AchievementEdge', node:
        | { __typename?: 'ContentAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'QuizAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'QuizCountAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'SimpleAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'StreakAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
       }> } };

export type AdminProjectSectionCountsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
  withTrend: Scalars['Boolean']['input'];
}>;


export type AdminProjectSectionCountsQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, activityTrend?: Array<{ __typename?: 'ProjectActivityPoint', date: any, points: number, activeUsers: number }> }, challenges: { __typename?: 'ChallengeConnection', totalCount: number }, achievements: { __typename?: 'AchievementConnection', totalCount: number }, achievementBadges?: { __typename?: 'AchievementConnection', edges: Array<{ __typename?: 'AchievementEdge', node:
        | { __typename?: 'ContentAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'QuizAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'QuizCountAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'SimpleAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'StreakAchievement', id: string, name: string, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
       }> }, events: { __typename?: 'EventConnection', totalCount: number }, superteams: { __typename?: 'SuperTeamConnection', totalCount: number }, teams: { __typename?: 'TeamConnection', totalCount: number }, users: { __typename?: 'UserConnection', totalCount: number } };

export type CreateScoreAdjustmentMutationVariables = Exact<{
  input: CreateScoreAdjustmentInput;
}>;


export type CreateScoreAdjustmentMutation = { __typename?: 'Mutation', createScoreAdjustment: { __typename?: 'ScoreJournal', id: string, points: number, reason?: string | null } };

export type AdminSetUserConsentMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
  consentId: Scalars['ID']['input'];
  action: ConsentAction;
}>;


export type AdminSetUserConsentMutation = { __typename?: 'Mutation', adminSetUserConsent: { __typename?: 'UserConsentHistoryEntry', id: string, action: ConsentAction } };

export type SyncUserMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
}>;


export type SyncUserMutation = { __typename?: 'Mutation', syncUser: { __typename?: 'SyncUserResult', contentEventsProcessed: number, churchUpdated: boolean, churchLockSkipped: boolean, personUuidUpdated: boolean, user: { __typename?: 'User', id: string, name: string, personUuid?: string | null, churchLockedUntil?: any | null, church: { __typename?: 'Church', id: string, name: string } } } };

export type LockUserChurchMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
}>;


export type LockUserChurchMutation = { __typename?: 'Mutation', lockUserChurch: { __typename?: 'User', id: string, churchLockedUntil?: any | null, church: { __typename?: 'Church', id: string, name: string } } };

export type UnlockUserChurchMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
}>;


export type UnlockUserChurchMutation = { __typename?: 'Mutation', unlockUserChurch: { __typename?: 'User', id: string, churchLockedUntil?: any | null, church: { __typename?: 'Church', id: string, name: string } } };

export type AdminUserRoleScopeOptionsQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminUserRoleScopeOptionsQuery = { __typename?: 'Query', churches: { __typename?: 'ChurchConnection', edges: Array<{ __typename?: 'ChurchEdge', node: { __typename?: 'Church', id: string, name: string } }> }, projects: { __typename?: 'ProjectConnection', edges: Array<{ __typename?: 'ProjectEdge', node: { __typename?: 'Project', id: string, name: string } }> } };

export type AdminUserRoleTeamOptionsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminUserRoleTeamOptionsQuery = { __typename?: 'Query', teams: { __typename?: 'TeamConnection', edges: Array<{ __typename?: 'TeamEdge', node: { __typename?: 'Team', id: string, name: string } }> } };

export type AdminProjectShellQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectShellQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, name: string, description: string, startDate: any, endDate: any, archivedAt?: boolean | null, branding: { __typename?: 'Branding', rounding: number, logoImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string }, dark: { __typename?: 'ColorSet', accent: string } } } } };

export type AdminChurchPageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminChurchPageQuery = { __typename?: 'Query', church: { __typename?: 'Church', id: string, name: string, country: string, category: ChurchCategory } };

export type UpdateChurchMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateChurchInput;
}>;


export type UpdateChurchMutation = { __typename?: 'Mutation', updateChurch: { __typename?: 'Church', id: string, name: string, country: string, category: ChurchCategory } };

export type AdminConsentPageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminConsentPageQuery = { __typename?: 'Query', consent: { __typename?: 'Consent', id: string, key: string, version: number, title: string, shortText: string, url?: string | null, publishedAt?: any | null, archivedAt?: any | null, managementType: ConsentManagementType, managedBy?: string | null, isRequired: boolean, body: { __typename?: 'MarkdownText', markdown: string, html: string }, project?: { __typename?: 'Project', id: string, name: string } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> } };

export type AdminConsentsPageQueryVariables = Exact<{
  includeArchived?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type AdminConsentsPageQuery = { __typename?: 'Query', adminConsents: Array<{ __typename?: 'Consent', id: string, key: string, version: number, title: string, publishedAt?: any | null, archivedAt?: any | null, managementType: ConsentManagementType, isRequired: boolean, project?: { __typename?: 'Project', id: string, name: string } | null }> };

export type AdminNewConsentProjectsQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminNewConsentProjectsQuery = { __typename?: 'Query', projects: { __typename?: 'ProjectConnection', edges: Array<{ __typename?: 'ProjectEdge', node: { __typename?: 'Project', id: string, name: string, startDate: any, endDate: any } }> } };

export type AdminFeedbackPageQueryVariables = Exact<{
  filter?: InputMaybe<FeedbackFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminFeedbackPageQuery = { __typename?: 'Query', feedback: { __typename?: 'FeedbackConnection', totalCount: number, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null }, edges: Array<{ __typename?: 'FeedbackEdge', cursor: string, node: { __typename?: 'UserFeedback', id: string, message: string, canContactMe: boolean, userAgent?: string | null, platform?: string | null, screenWidth?: number | null, screenHeight?: number | null, appVersion?: string | null, locale?: string | null, projectId?: string | null, timezone?: string | null, contextUrl?: string | null, tags: Array<string>, createdAt: any, handledAt?: any | null, user: { __typename?: 'User', id: string, name: string } } }> } };

export type AdminFeedbackFilteredUserQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminFeedbackFilteredUserQuery = { __typename?: 'Query', user: { __typename?: 'User', id: string, name: string } };

export type FeedbackTagsQueryVariables = Exact<{ [key: string]: never; }>;


export type FeedbackTagsQuery = { __typename?: 'Query', feedbackTags: Array<string> };

export type FeedbackPlatformsQueryVariables = Exact<{ [key: string]: never; }>;


export type FeedbackPlatformsQuery = { __typename?: 'Query', feedbackPlatforms: Array<string> };

export type UpdateFeedbackTagsMutationVariables = Exact<{
  feedbackId: Scalars['ID']['input'];
  tags: Array<Scalars['String']['input']> | Scalars['String']['input'];
}>;


export type UpdateFeedbackTagsMutation = { __typename?: 'Mutation', updateFeedbackTags: { __typename?: 'UserFeedback', id: string, tags: Array<string> } };

export type AdminHomeProjectsQueryVariables = Exact<{
  now: Scalars['DateTime']['input'];
}>;


export type AdminHomeProjectsQuery = { __typename?: 'Query', me: { __typename?: 'User', id: string, name: string }, projects: { __typename?: 'ProjectConnection', edges: Array<{ __typename?: 'ProjectEdge', node: { __typename?: 'Project', id: string, name: string, description: string, startDate: any, endDate: any, branding: { __typename?: 'Branding', logoImage?: { __typename?: 'Image', url: string } | null } } }> } };

export type AdminHomeFeedbackQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminHomeFeedbackQuery = { __typename?: 'Query', feedback: { __typename?: 'FeedbackConnection', totalCount: number, edges: Array<{ __typename?: 'FeedbackEdge', node: { __typename?: 'UserFeedback', id: string, message: string, createdAt: any, tags: Array<string>, user: { __typename?: 'User', id: string, name: string } } }> } };

export type AdminBulkJobsPageQueryVariables = Exact<{
  filter?: InputMaybe<BulkJobFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminBulkJobsPageQuery = { __typename?: 'Query', bulkJobs: { __typename?: 'BulkJobConnection', totalCount: number, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null }, edges: Array<{ __typename?: 'BulkJobEdge', cursor: string, node: { __typename?: 'BulkJob', id: string, operationType: string, status: BulkJobStatus, totalCount: number, processedCount: number, successCount: number, failureCount: number, errorMessage?: string | null, createdAt: any, startedAt?: any | null, completedAt?: any | null } }> } };

export type MaintenanceScoreJournalPreviewQueryVariables = Exact<{
  achievementId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
}>;


export type MaintenanceScoreJournalPreviewQuery = { __typename?: 'Query', previewMissingScoreJournal: { __typename?: 'MissingScoreJournalPreview', totalUsers: number, totalEvents: number, affectedUsers: Array<{ __typename?: 'MissingScoreJournalUser', eventCount: number, user: { __typename?: 'User', id: string, name: string } }> } };

export type MaintenanceContentProgressPreviewQueryVariables = Exact<{
  first?: InputMaybe<Scalars['Int']['input']>;
}>;


export type MaintenanceContentProgressPreviewQuery = { __typename?: 'Query', previewMissingContentProgress: { __typename?: 'MissingContentProgressPreview', totalUsers: number, totalEvents: number, affectedUsers: Array<{ __typename?: 'MissingContentProgressUser', eventCount: number, user: { __typename?: 'User', id: string, name: string } }> } };

export type FixMissingContentProgressAsyncMutationVariables = Exact<{ [key: string]: never; }>;


export type FixMissingContentProgressAsyncMutation = { __typename?: 'Mutation', fixMissingContentProgressAsync: Array<{ __typename?: 'BulkJob', id: string, operationType: string, status: BulkJobStatus, totalCount: number, processedCount: number, successCount: number, failureCount: number, errorMessage?: string | null }> };

export type BulkJobStatusQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type BulkJobStatusQuery = { __typename?: 'Query', bulkJob?: { __typename?: 'BulkJob', id: string, status: BulkJobStatus, totalCount: number, processedCount: number, successCount: number, failureCount: number, errorMessage?: string | null, completedAt?: any | null } | null };

export type MaintenanceStreakProgressPreviewQueryVariables = Exact<{ [key: string]: never; }>;


export type MaintenanceStreakProgressPreviewQuery = { __typename?: 'Query', previewMissingStreakProgress: { __typename?: 'MissingStreakProgressPreview', totalUsers: number, totalEvents: number, affectedUsers: Array<{ __typename?: 'MissingStreakProgressUser', eventCount: number, user: { __typename?: 'User', id: string, name: string } }> } };

export type FixMissingStreakProgressAsyncMutationVariables = Exact<{ [key: string]: never; }>;


export type FixMissingStreakProgressAsyncMutation = { __typename?: 'Mutation', fixMissingStreakProgressAsync: Array<{ __typename?: 'BulkJob', id: string, operationType: string, status: BulkJobStatus, totalCount: number, processedCount: number, successCount: number, failureCount: number, errorMessage?: string | null }> };

export type ChurchAdminsPageQueryVariables = Exact<{
  churchId: Scalars['ID']['input'];
}>;


export type ChurchAdminsPageQuery = { __typename?: 'Query', usersWithRole: Array<{ __typename?: 'User', id: string, name: string, email: string }>, users: { __typename?: 'UserConnection', edges: Array<{ __typename?: 'UserEdge', node: { __typename?: 'User', id: string, name: string, email: string } }> } };

export type AdminKickOffPageQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminKickOffPageQuery = { __typename?: 'Query', frontendConfig: any, myCurrentProject: { __typename?: 'Project', myChurchTeams: Array<{ __typename?: 'Team', members: Array<{ __typename?: 'TeamMember', id: string, isTeamLead: boolean }> }> } };

export type ChurchAdminStatisticsPageQueryVariables = Exact<{ [key: string]: never; }>;


export type ChurchAdminStatisticsPageQuery = { __typename?: 'Query', churchAdminStatistics: { __typename?: 'ChurchAdminStatistics', churchId: string, churchName: string, projectId: string, projectName: string, totalUsersInTeams: number, lastUpdatedAt: any, ageGroups: Array<{ __typename?: 'AgeGroupStats', ageGroup: string, userCount: number, averageScore: number }>, userScores: Array<{ __typename?: 'UserScore', userId: string, totalScore: number }> } };

export type MyChurchUnitsPageQueryVariables = Exact<{
  filter?: InputMaybe<UserFilter>;
}>;


export type MyChurchUnitsPageQuery = { __typename?: 'Query', users: { __typename?: 'UserConnection', edges: Array<{ __typename?: 'UserEdge', node: { __typename?: 'User', id: string, name: string, age?: number | null, gender: Gender, teams: Array<{ __typename?: 'Team', id: string, name: string }> } }> }, myCurrentProject: { __typename?: 'Project', id: string, name: string, myChurchTeams: Array<{ __typename?: 'Team', id: string, name: string, leaderboardExcluded: boolean, averageAge?: number | null, joinCode: string, members: Array<{ __typename?: 'TeamMember', id: string, name: string, isTeamLead: boolean, user: { __typename?: 'User', id: string, age?: number | null, gender: Gender } }> }> } };

export type AdminProjectAchievementPageQueryVariables = Exact<{
  achievementId: Scalars['ID']['input'];
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectAchievementPageQuery = { __typename?: 'Query', participants: { __typename?: 'UserConnection', totalCount: number }, achievement:
    | { __typename: 'ContentAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, notificationText: string, awardedUserCount: number, points: number, hidden: boolean, awardableFrom?: any | null, items: Array<{ __typename?: 'ContentItem', id: string, sortOrder: number, externalContent: { __typename?: 'ExternalContent', id: string, planId: string, taskId: string, contentId?: string | null, contentType: ExternalContentType, publishedAt?: any | null, source: string, syncedAt: any, createdAt: any, updatedAt: any, title?: string | null, translations: Array<{ __typename?: 'ExternalContentTranslation', languageCode: string, title?: string | null }> } }>, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }>, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'QuizAchievement', minScorePercentage?: number | null, requireCompletion: boolean, id: string, name: string, descriptionPending: string, descriptionCompleted: string, notificationText: string, awardedUserCount: number, points: number, hidden: boolean, awardableFrom?: any | null, quiz?: { __typename?: 'Quiz', id: string, name: string } | null, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }>, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'QuizCountAchievement', requiredCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, notificationText: string, awardedUserCount: number, points: number, hidden: boolean, awardableFrom?: any | null, quizzes: Array<{ __typename?: 'Quiz', id: string }>, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }>, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'SimpleAchievement', id: string, name: string, descriptionPending: string, descriptionCompleted: string, notificationText: string, awardedUserCount: number, points: number, hidden: boolean, awardableFrom?: any | null, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }>, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'StreakAchievement', totalItems: number, completedItemCount: number, id: string, name: string, descriptionPending: string, descriptionCompleted: string, notificationText: string, awardedUserCount: number, points: number, hidden: boolean, awardableFrom?: any | null, items: Array<{ __typename?: 'ContentItem', id: string, sortOrder: number, externalContent: { __typename?: 'ExternalContent', id: string, planId: string, taskId: string, contentType: ExternalContentType, title?: string | null, source: string, publishedAt?: any | null } }>, imagePendingObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }>, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
   };

export type AdminProjectAchievementsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectAchievementsQuery = { __typename?: 'Query', participants: { __typename?: 'UserConnection', totalCount: number }, achievements: { __typename?: 'AchievementConnection', edges: Array<{ __typename?: 'AchievementEdge', node:
        | { __typename?: 'ContentAchievement', id: string, name: string, descriptionPending: string, points: number, hidden: boolean, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'QuizAchievement', id: string, name: string, descriptionPending: string, points: number, hidden: boolean, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'QuizCountAchievement', id: string, name: string, descriptionPending: string, points: number, hidden: boolean, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'SimpleAchievement', id: string, name: string, descriptionPending: string, points: number, hidden: boolean, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
        | { __typename?: 'StreakAchievement', id: string, name: string, descriptionPending: string, points: number, hidden: boolean, awardedUserCount: number, imageCompletedObject: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } }
       }> } };

export type AdminProjectAchievementsNewPageQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectAchievementsNewPageQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } };

export type AdminProjectChallengePageQueryVariables = Exact<{
  challengeId: Scalars['ID']['input'];
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectChallengePageQuery = { __typename?: 'Query', participants: { __typename?: 'UserConnection', totalCount: number }, challenge:
    | { __typename: 'ExternalChallenge', url: string, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, completionCount: number, image?: { __typename?: 'Image', url: string } | null, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'PluginChallenge', pluginChallengeId: string, id: string, name: string, description: any, buttonText?: string | null, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, completionCount: number, image?: { __typename?: 'Image', url: string } | null, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'QuizChallenge', id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, completionCount: number, quiz: { __typename?: 'Quiz', id: string, completionPoints: number, randomizeQuestions: boolean, revealCorrectAnswers: boolean, timeoutSeconds?: number | null, questions: Array<
          | { __typename?: 'FreeTextQuestion', id: string }
          | { __typename?: 'JsonQuestion', id: string }
          | { __typename?: 'MapPinQuestion', id: string }
          | { __typename?: 'NumberQuestion', id: string }
          | { __typename?: 'OrderingQuestion', id: string }
          | { __typename?: 'PredefinedQuestion', id: string }
        > }, image?: { __typename?: 'Image', url: string } | null, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
    | { __typename: 'SimpleChallenge', allowSelfCompletion: boolean, id: string, name: string, description: any, buttonText: string, notificationText: string, publishedAt?: any | null, visibleAt?: any | null, startedAt?: any | null, endTime?: any | null, completionCount: number, image?: { __typename?: 'Image', url: string } | null, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } }, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
   };

export type AdminChallengeQuizPageQueryVariables = Exact<{
  challengeId: Scalars['ID']['input'];
}>;


export type AdminChallengeQuizPageQuery = { __typename?: 'Query', challenge:
    | { __typename: 'ExternalChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'PluginChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'QuizChallenge', id: string, name: string, quiz: { __typename?: 'Quiz', id: string, name: string, description: string, timeoutSeconds?: number | null, randomizeQuestions: boolean, revealCorrectAnswers: boolean, allowRetakes: boolean, completionPoints: number, image?: { __typename?: 'Image', url: string } | null, questions: Array<
          | { __typename: 'FreeTextQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
          | { __typename: 'JsonQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
          | { __typename: 'MapPinQuestion', scoringMode: MapPinScoringMode, mapWidth: number, mapHeight: number, fullPointsRadius?: number | null, zeroPointsRadius?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, mapImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, correctPosition?: { __typename?: 'MapPoint', x: number, y: number } | null, correctArea?: Array<{ __typename?: 'MapPoint', x: number, y: number }> | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
          | { __typename: 'NumberQuestion', minValue?: number | null, maxValue?: number | null, stepValue?: number | null, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
          | { __typename: 'OrderingQuestion', id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, orderingItems: Array<{ __typename?: 'QuizOrderingItem', id: string, itemText: string, correctOrder?: number | null }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
          | { __typename: 'PredefinedQuestion', allowMultipleSelection: boolean, answerLabelStyle: QuizAnswerLabelStyle, id: string, questionText: string, description?: string | null, questionOrder: number, timeoutSeconds?: number | null, points?: number | null, bettingEnabled: boolean, bettingMinPercentage?: number | null, bettingMaxPercentage?: number | null, bettingMinAbsolute?: number | null, bettingMaxAbsolute?: number | null, bettingMultiplierCorrect?: number | null, bettingMultiplierWrong?: number | null, predefinedAnswers: Array<{ __typename?: 'QuizPredefinedAnswer', id: string, answerText: string, description?: string | null, answerOrder: number, isCorrect?: boolean | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }>, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }
        > }, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
    | { __typename: 'SimpleChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } }
   };

export type ReorderQuizQuestionsMutationVariables = Exact<{
  quizId: Scalars['ID']['input'];
  questionIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type ReorderQuizQuestionsMutation = { __typename?: 'Mutation', reorderQuizQuestions: Array<
    | { __typename?: 'FreeTextQuestion', id: string, questionOrder: number }
    | { __typename?: 'JsonQuestion', id: string, questionOrder: number }
    | { __typename?: 'MapPinQuestion', id: string, questionOrder: number }
    | { __typename?: 'NumberQuestion', id: string, questionOrder: number }
    | { __typename?: 'OrderingQuestion', id: string, questionOrder: number }
    | { __typename?: 'PredefinedQuestion', id: string, questionOrder: number }
  > };

export type AdminChallengeResultsPageQueryVariables = Exact<{
  challengeId: Scalars['ID']['input'];
}>;


export type AdminChallengeResultsPageQuery = { __typename?: 'Query', challenge:
    | { __typename: 'ExternalChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string } }
    | { __typename: 'PluginChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string } }
    | { __typename: 'QuizChallenge', id: string, name: string, quiz: { __typename?: 'Quiz', id: string, name: string }, project: { __typename?: 'Project', id: string, name: string } }
    | { __typename: 'SimpleChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string } }
   };

export type AdminQuizResultsQueryVariables = Exact<{
  quizId: Scalars['ID']['input'];
}>;


export type AdminQuizResultsQuery = { __typename?: 'Query', quizResults: { __typename?: 'QuizResults', submissionCount: number, participantCount: number, sessionCount: number, averageScore?: number | null, averageMaxScore?: number | null, averageScorePercentage?: number | null, questions: Array<
      | { __typename: 'FreeTextQuestionResults', distinctCount: number, responses: Array<string>, responseCount: number, groups: Array<{ __typename?: 'FreeTextGroup', text: string, count: number, percentage: number }>, question:
          | { __typename?: 'FreeTextQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'JsonQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'MapPinQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'NumberQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'OrderingQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'PredefinedQuestion', id: string, questionText: string, questionOrder: number }
         }
      | { __typename: 'JsonQuestionResults', responseCount: number, question:
          | { __typename?: 'FreeTextQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'JsonQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'MapPinQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'NumberQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'OrderingQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'PredefinedQuestion', id: string, questionText: string, questionOrder: number }
         }
      | { __typename: 'MapPinQuestionResults', responseCount: number, question:
          | { __typename?: 'FreeTextQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'JsonQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'MapPinQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'NumberQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'OrderingQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'PredefinedQuestion', id: string, questionText: string, questionOrder: number }
         }
      | { __typename: 'NumberQuestionResults', average?: number | null, median?: number | null, min?: number | null, max?: number | null, responseCount: number, buckets: Array<{ __typename?: 'NumberBucket', from: number, to: number, count: number, percentage: number }>, question:
          | { __typename?: 'FreeTextQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'JsonQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'MapPinQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'NumberQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'OrderingQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'PredefinedQuestion', id: string, questionText: string, questionOrder: number }
         }
      | { __typename: 'OrderingQuestionResults', fullyCorrectCount: number, responseCount: number, items: Array<{ __typename?: 'OrderingItemResult', correctPosition: number, correctlyPlacedCount: number, percentage: number, item: { __typename?: 'QuizOrderingItem', id: string, itemText: string } }>, question:
          | { __typename?: 'FreeTextQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'JsonQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'MapPinQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'NumberQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'OrderingQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'PredefinedQuestion', id: string, questionText: string, questionOrder: number }
         }
      | { __typename: 'PredefinedQuestionResults', correctCount: number, responseCount: number, options: Array<{ __typename?: 'PredefinedOptionResult', count: number, percentage: number, isCorrect: boolean, answer: { __typename?: 'QuizPredefinedAnswer', id: string, answerText: string } }>, question:
          | { __typename?: 'FreeTextQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'JsonQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'MapPinQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'NumberQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'OrderingQuestion', id: string, questionText: string, questionOrder: number }
          | { __typename?: 'PredefinedQuestion', id: string, questionText: string, questionOrder: number }
         }
    > } };

export type AdminChallengeSessionsPageQueryVariables = Exact<{
  challengeId: Scalars['ID']['input'];
}>;


export type AdminChallengeSessionsPageQuery = { __typename?: 'Query', challenge:
    | { __typename: 'ExternalChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string } }
    | { __typename: 'PluginChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string } }
    | { __typename: 'QuizChallenge', id: string, name: string, quiz: { __typename?: 'Quiz', id: string }, project: { __typename?: 'Project', id: string, name: string } }
    | { __typename: 'SimpleChallenge', id: string, name: string, project: { __typename?: 'Project', id: string, name: string } }
   };

export type AdminProjectChallengesQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
  filter?: InputMaybe<ChallengeFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminProjectChallengesQuery = { __typename?: 'Query', participants: { __typename?: 'UserConnection', totalCount: number }, challenges: { __typename?: 'ChallengeConnection', totalCount: number, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null }, edges: Array<{ __typename?: 'ChallengeEdge', cursor: string, node:
        | { __typename: 'ExternalChallenge', id: string, name: string, description: any, completionCount: number, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
        | { __typename: 'PluginChallenge', id: string, name: string, description: any, completionCount: number, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
        | { __typename: 'QuizChallenge', id: string, name: string, description: any, completionCount: number, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
        | { __typename: 'SimpleChallenge', id: string, name: string, description: any, completionCount: number, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null }
       }> } };

export type AdminProjectChallengeNewPageQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectChallengeNewPageQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, name: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } } };

export type AdminProjectConsentsPageQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
  includeArchived?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type AdminProjectConsentsPageQuery = { __typename?: 'Query', adminConsents: Array<{ __typename?: 'Consent', id: string, key: string, version: number, title: string, publishedAt?: any | null, archivedAt?: any | null, managementType: ConsentManagementType, isRequired: boolean, project?: { __typename?: 'Project', id: string, name: string } | null }> };

export type AdminProjectEditPageQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectEditPageQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, name: string, description: string, startDate: any, endDate: any, archivedAt?: boolean | null, infoMessageStart?: any | null, infoMessageEnd?: any | null, branding: { __typename?: 'Branding', rounding: number, logoImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, bannerImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } }, rules?: { __typename?: 'MarkdownText', markdown: string, html: string } | null, infoMessage?: { __typename?: 'MarkdownText', markdown: string, html: string } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> } };

export type AdminProjectEventPageQueryVariables = Exact<{
  eventId: Scalars['ID']['input'];
}>;


export type AdminProjectEventPageQuery = { __typename?: 'Query', event: { __typename?: 'Event', id: string, name: string, description: string, startDate: any, endDate: any, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }>, parentProject: { __typename?: 'Project', id: string, name: string } } };

export type AdminProjectEventsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectEventsQuery = { __typename?: 'Query', events: { __typename?: 'EventConnection', edges: Array<{ __typename?: 'EventEdge', node: { __typename?: 'Event', id: string, name: string, description: string, startDate: any, endDate: any } }> } };

export type AdminProjectOverviewQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
  withTrend: Scalars['Boolean']['input'];
}>;


export type AdminProjectOverviewQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, activityTrend?: Array<{ __typename?: 'ProjectActivityPoint', date: any, points: number, activeUsers: number }> }, users: { __typename?: 'UserConnection', totalCount: number }, teams: { __typename?: 'TeamConnection', totalCount: number }, challenges: { __typename?: 'ChallengeConnection', totalCount: number }, achievements: { __typename?: 'AchievementConnection', totalCount: number }, events: { __typename?: 'EventConnection', totalCount: number }, superteams: { __typename?: 'SuperTeamConnection', totalCount: number }, currentProject: { __typename?: 'Project', id: string } };

export type AdminSetCurrentProjectMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminSetCurrentProjectMutation = { __typename?: 'Mutation', setCurrentProject: { __typename?: 'Project', id: string, name: string } };

export type AdminProjectLeaderboardPageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminProjectLeaderboardPageQuery = { __typename?: 'Query', leaderboardConfig: { __typename?: 'LeaderboardConfig', id: string, name: string, entityType: LeaderboardEntityType, limitMode: LeaderboardLimitMode, maxEntries?: number | null, sortOrder: number, isActive: boolean, project: { __typename?: 'Project', id: string, branding: { __typename?: 'Branding', colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } } }, event?: { __typename?: 'Event', id: string, name: string } | null, filter?: { __typename?: 'LeaderboardFilterView', myChurch?: boolean | null, myTeam?: boolean | null, mySuperTeam?: boolean | null, minScore?: number | null, maxScore?: number | null, churchId?: string | null, country?: string | null, churchCategory?: ChurchCategory | null, gender?: Gender | null, teamId?: string | null, superTeamId?: string | null, ageRange?: { __typename?: 'AgeRange', min: number, max: number } | null } | null } };

export type AdminProjectLeaderboardsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectLeaderboardsQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, leaderboards: Array<{ __typename?: 'LeaderboardConfig', id: string, name: string, entityType: LeaderboardEntityType, limitMode: LeaderboardLimitMode, maxEntries?: number | null, sortOrder: number, isActive: boolean, event?: { __typename?: 'Event', id: string, name: string } | null, filter?: { __typename?: 'LeaderboardFilterView', myChurch?: boolean | null, myTeam?: boolean | null, mySuperTeam?: boolean | null, minScore?: number | null, maxScore?: number | null, churchId?: string | null, country?: string | null, churchCategory?: ChurchCategory | null, gender?: Gender | null, teamId?: string | null, superTeamId?: string | null, ageRange?: { __typename?: 'AgeRange', min: number, max: number } | null } | null }> } };

export type AdminExternalLinksQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminExternalLinksQuery = { __typename?: 'Query', project: { __typename?: 'Project', id: string, externalLinks: Array<{ __typename?: 'ExternalLink', id: string, title: string, description?: string | null, url: string, sortOrder: number, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, translationStatus: Array<{ __typename?: 'TranslationFieldStatus', languageCode: string, fields: Array<string> }> }> } };

export type AdminScoresPageQueryVariables = Exact<{
  filter?: InputMaybe<ScoreJournalFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminScoresPageQuery = { __typename?: 'Query', adminScoreJournal: { __typename?: 'ScoreJournalConnection', totalCount: number, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null }, edges: Array<{ __typename?: 'ScoreJournalEdge', cursor: string, node: { __typename?: 'ScoreJournal', id: string, points: number, sourceType: ScoreSourceType, reason?: string | null, createdAt: any, user: { __typename?: 'User', id: string, name: string }, project: { __typename?: 'Project', id: string, name: string }, awardedBy?: { __typename?: 'User', id: string, name: string } | null } }> } };

export type AdminScoresFilteredUserQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminScoresFilteredUserQuery = { __typename?: 'Query', user: { __typename?: 'User', id: string, name: string } };

export type DeleteScoreJournalEntryMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteScoreJournalEntryMutation = { __typename?: 'Mutation', deleteScoreJournalEntry: boolean };

export type AdminSuperTeamDetailPageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
  projectId: Scalars['ID']['input'];
}>;


export type AdminSuperTeamDetailPageQuery = { __typename?: 'Query', superteam: { __typename?: 'SuperTeam', id: string, name: string, description: string, color?: string | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, teams: Array<{ __typename?: 'Team', id: string, name: string, description: string }> }, teams: { __typename?: 'TeamConnection', edges: Array<{ __typename?: 'TeamEdge', node: { __typename?: 'Team', id: string, name: string, superTeam?: { __typename?: 'SuperTeam', id: string } | null } }> } };

export type AdminProjectSuperteamsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminProjectSuperteamsQuery = { __typename?: 'Query', superteams: { __typename?: 'SuperTeamConnection', edges: Array<{ __typename?: 'SuperTeamEdge', node: { __typename?: 'SuperTeam', id: string, name: string, description: string, color?: string | null, image?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, teams: Array<{ __typename?: 'Team', id: string }> } }> } };

export type AdminTeamPageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminTeamPageQuery = { __typename?: 'Query', team: { __typename?: 'Team', id: string, name: string, description: string, joinCode: string, leaderboardExcluded: boolean, averageAge?: number | null, members: Array<{ __typename?: 'TeamMember', id: string, name: string, isTeamLead: boolean, joinedAt: string, user: { __typename?: 'User', id: string, image?: { __typename?: 'Image', url: string } | null }, church: { __typename?: 'Church', id: string, name: string } }>, superTeam?: { __typename?: 'SuperTeam', id: string, name: string } | null, memberLeaderboard: Array<{ __typename?: 'LeaderboardEntry', id: string, score: number, rank?: number | null }> } };

export type AdminTeamsPageQueryVariables = Exact<{
  filter?: InputMaybe<TeamFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminTeamsPageQuery = { __typename?: 'Query', teams: { __typename?: 'TeamConnection', totalCount: number, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null }, edges: Array<{ __typename?: 'TeamEdge', cursor: string, node: { __typename?: 'Team', id: string, name: string, description: string, members: Array<{ __typename?: 'TeamMember', id: string }>, parentProject: { __typename?: 'Project', id: string, name: string }, superTeam?: { __typename?: 'SuperTeam', id: string, name: string } | null } }> } };

export type AdminTeamsPageSuperTeamsQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminTeamsPageSuperTeamsQuery = { __typename?: 'Query', superteams: { __typename?: 'SuperTeamConnection', edges: Array<{ __typename?: 'SuperTeamEdge', node: { __typename?: 'SuperTeam', id: string, name: string } }> } };

export type AdminProjectsPageQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminProjectsPageQuery = { __typename?: 'Query', projects: { __typename?: 'ProjectConnection', edges: Array<{ __typename?: 'ProjectEdge', node: { __typename?: 'Project', id: string, name: string, description: string, endDate: any, startDate: any, branding: { __typename?: 'Branding', logoImage?: { __typename?: 'Image', url: string } | null } } }> }, currentProject: { __typename?: 'Project', id: string } };

export type AdminSettingsPageQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminSettingsPageQuery = { __typename?: 'Query', settings: Array<{ __typename?: 'Setting', key: string, value: string, valueType: SettingValueType, description?: string | null, requiresRestart: boolean, envVar?: string | null, editable: boolean }>, currentProject: { __typename?: 'Project', id: string, name: string }, projects: { __typename?: 'ProjectConnection', edges: Array<{ __typename?: 'ProjectEdge', node: { __typename?: 'Project', id: string, name: string, startDate: any, endDate: any } }> } };

export type SetCurrentProjectMutationVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type SetCurrentProjectMutation = { __typename?: 'Mutation', setCurrentProject: { __typename?: 'Project', id: string, name: string } };

export type SetSettingsMutationVariables = Exact<{
  input: Array<SettingInput> | SettingInput;
}>;


export type SetSettingsMutation = { __typename?: 'Mutation', setSettings: Array<{ __typename?: 'Setting', key: string, value: string }> };

export type LegacyTeamRedirectQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type LegacyTeamRedirectQuery = { __typename?: 'Query', team: { __typename?: 'Team', id: string, parentProject: { __typename?: 'Project', id: string } } };

export type AdminAchievementsForPickerQueryVariables = Exact<{
  projectId: Scalars['ID']['input'];
}>;


export type AdminAchievementsForPickerQuery = { __typename?: 'Query', achievements: { __typename?: 'AchievementConnection', edges: Array<{ __typename?: 'AchievementEdge', node:
        | { __typename: 'ContentAchievement', id: string, name: string }
        | { __typename: 'QuizAchievement', id: string, name: string }
        | { __typename: 'QuizCountAchievement', id: string, name: string }
        | { __typename: 'SimpleAchievement', id: string, name: string }
        | { __typename: 'StreakAchievement', id: string, name: string }
       }> } };

export type AdminCheckAchievementProgressQueryVariables = Exact<{
  userId: Scalars['ID']['input'];
  achievementId: Scalars['ID']['input'];
}>;


export type AdminCheckAchievementProgressQuery = { __typename?: 'Query', adminCheckAchievementProgress: { __typename?: 'AdminAchievementProgress', alreadyAwarded: boolean, awardedAt?: any | null, completedCount: number, totalCount: number, achievement:
      | { __typename: 'ContentAchievement', id: string, name: string, points: number }
      | { __typename: 'QuizAchievement' }
      | { __typename: 'QuizCountAchievement' }
      | { __typename: 'SimpleAchievement' }
      | { __typename: 'StreakAchievement', id: string, name: string, points: number }
    , items: Array<{ __typename?: 'AdminAchievementItemProgress', completed: boolean, completedAt?: any | null, completeBy?: any | null, completedWithinDeadline?: boolean | null, contentItem: { __typename?: 'ContentItem', id: string, sortOrder: number, externalContent: { __typename?: 'ExternalContent', id: string, title?: string | null, taskId: string, contentType: ExternalContentType } } }> } };

export type AdminAwardAchievementMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
  achievementId: Scalars['ID']['input'];
}>;


export type AdminAwardAchievementMutation = { __typename?: 'Mutation', awardAchievement:
    | { __typename?: 'ContentAchievement', id: string, name: string }
    | { __typename?: 'QuizAchievement', id: string, name: string }
    | { __typename?: 'QuizCountAchievement', id: string, name: string }
    | { __typename?: 'SimpleAchievement', id: string, name: string }
    | { __typename?: 'StreakAchievement', id: string, name: string }
   };

export type AdminUserPageCurrentProjectQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminUserPageCurrentProjectQuery = { __typename?: 'Query', currentProject: { __typename?: 'Project', id: string } };

export type AdminUserPageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
  projectId: Scalars['ID']['input'];
}>;


export type AdminUserPageQuery = { __typename?: 'Query', user: { __typename?: 'User', id: string, personUuid?: string | null, createdAt: any, scrubbedAt?: any | null, name: string, email: string, membersId: string, age?: number | null, language: string, churchLockedUntil?: any | null, points: number, image?: { __typename?: 'Image', url: string } | null, pointsByProject: Array<{ __typename?: 'UserProjectPoints', projectId: string, projectName: string, points: number }>, church: { __typename?: 'Church', id: string, name: string }, teams: Array<{ __typename?: 'Team', id: string, name: string, parentProject: { __typename?: 'Project', id: string, name: string } }>, roles: Array<{ __typename?: 'UserRole', id: string, role: RoleType, scope?: { __typename?: 'RoleScope', id: string, type: ScopeType, church?: { __typename?: 'Church', id: string, name: string } | null, project?: { __typename?: 'Project', id: string, name: string } | null, team?: { __typename?: 'Team', id: string, name: string } | null } | null }>, consentStatus: { __typename?: 'ConsentStatus', acceptedConsents: Array<{ __typename?: 'UserConsent', id: string, action: ConsentAction, actionDate: any, consent: { __typename?: 'Consent', id: string, key: string, title: string, version: number, managementType: ConsentManagementType } }>, rejectedConsents: Array<{ __typename?: 'UserConsent', id: string, action: ConsentAction, actionDate: any, consent: { __typename?: 'Consent', id: string, key: string, title: string, version: number } }>, pendingConsents: Array<{ __typename?: 'Consent', id: string, key: string, title: string, version: number }> } }, adminScoreJournal: { __typename?: 'ScoreJournalConnection', totalCount: number, edges: Array<{ __typename?: 'ScoreJournalEdge', node: { __typename?: 'ScoreJournal', id: string, points: number, sourceType: ScoreSourceType, reason?: string | null, createdAt: any, project: { __typename?: 'Project', id: string, name: string }, awardedBy?: { __typename?: 'User', id: string, name: string } | null } }> }, feedback: { __typename?: 'FeedbackConnection', totalCount: number, edges: Array<{ __typename?: 'FeedbackEdge', node: { __typename?: 'UserFeedback', id: string, message: string, canContactMe: boolean, userAgent?: string | null, platform?: string | null, screenWidth?: number | null, screenHeight?: number | null, appVersion?: string | null, createdAt: any } }> } };

export type AdminUsersPageQueryVariables = Exact<{
  filter?: InputMaybe<UserFilter>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type AdminUsersPageQuery = { __typename?: 'Query', users: { __typename?: 'UserConnection', totalCount: number, pageInfo: { __typename?: 'PageInfo', hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null }, edges: Array<{ __typename?: 'UserEdge', cursor: string, node: { __typename?: 'User', id: string, name: string, email: string, image?: { __typename?: 'Image', url: string } | null, church: { __typename?: 'Church', id: string, name: string }, roles: Array<{ __typename?: 'UserRole', id: string, role: RoleType }> } }> } };

export type AdminUsersPageChurchesQueryVariables = Exact<{ [key: string]: never; }>;


export type AdminUsersPageChurchesQuery = { __typename?: 'Query', churches: { __typename?: 'ChurchConnection', edges: Array<{ __typename?: 'ChurchEdge', node: { __typename?: 'Church', id: string, name: string } }> } };

export type PointHistoryQueryVariables = Exact<{
  last?: InputMaybe<Scalars['Int']['input']>;
}>;


export type PointHistoryQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', journal: { __typename?: 'ScoreJournalConnection', edges: Array<{ __typename?: 'ScoreJournalEdge', node: { __typename?: 'ScoreJournal', id: string, sourceType: ScoreSourceType, reason?: string | null, points: number, createdAt: any, source?:
            | { __typename: 'ContentAchievement', id: string, name: string }
            | { __typename: 'Event', id: string, name: string }
            | { __typename: 'ExternalChallenge', id: string, name: string }
            | { __typename: 'PluginChallenge', id: string, name: string }
            | { __typename: 'QuizAchievement', id: string, name: string }
            | { __typename: 'QuizChallenge', id: string, name: string }
            | { __typename: 'QuizCountAchievement', id: string, name: string }
            | { __typename: 'SimpleAchievement', id: string, name: string }
            | { __typename: 'SimpleChallenge', id: string, name: string }
            | { __typename: 'StreakAchievement', id: string, name: string }
           | null } }> } } };

export type ProjectRulesQueryVariables = Exact<{ [key: string]: never; }>;


export type ProjectRulesQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', rules?: { __typename?: 'MarkdownText', markdown: string, html: string } | null } };

export type CurrentProjectQueryVariables = Exact<{ [key: string]: never; }>;


export type CurrentProjectQuery = { __typename?: 'Query', myCurrentProject: { __typename?: 'Project', id: string, activeChallengesCount: number, branding: { __typename?: 'Branding', rounding: number, logoImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, bannerImage?: { __typename?: 'Image', url: string, width?: number | null, height?: number | null, blurhash?: string | null } | null, colors: { __typename?: 'Colors', light: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string }, dark: { __typename?: 'ColorSet', accent: string, accentContrast: string, onAccent: string, backgroundDefault: string, backgroundRaised: string, backgroundIndent: string, textDefault: string, textMuted: string, textHint: string, shadowDefault: string, shadowBlank: string, borderDefault: string } } }, leaderboards: Array<{ __typename?: 'LeaderboardConfig', id: string }> } };

export const ImageFieldsFragmentDoc = gql`
    fragment ImageFields on Image {
  url
  width
  height
  blurhash
}
    `;
export const ColorSetFieldsFragmentDoc = gql`
    fragment ColorSetFields on ColorSet {
  accent
  accentContrast
  onAccent
  backgroundDefault
  backgroundRaised
  backgroundIndent
  textDefault
  textMuted
  textHint
  shadowDefault
  shadowBlank
  borderDefault
}
    `;
export const BrandingColorsFieldsFragmentDoc = gql`
    fragment BrandingColorsFields on Colors {
  light {
    ...ColorSetFields
  }
  dark {
    ...ColorSetFields
  }
}
    ${ColorSetFieldsFragmentDoc}`;
export const BrandingFieldsFragmentDoc = gql`
    fragment BrandingFields on Branding {
  logoImage {
    ...ImageFields
  }
  bannerImage {
    ...ImageFields
  }
  rounding
  colors {
    ...BrandingColorsFields
  }
}
    ${ImageFieldsFragmentDoc}
${BrandingColorsFieldsFragmentDoc}`;
export const ChallengeFieldsFragmentDoc = gql`
    fragment ChallengeFields on Challenge {
  __typename
  id
  name
  description
  image {
    ...ImageFields
  }
  buttonText
  notificationText
  publishedAt
  visibleAt
  startedAt
  endTime
  requiresTeamMembership
  requiresSuperTeamMembership
  userCompletedAt
  userEnrolledAt
  ... on SimpleChallenge {
    allowSelfCompletion
  }
  ... on ExternalChallenge {
    url
  }
  ... on QuizChallenge {
    quiz {
      timeoutSeconds
      randomizeQuestions
      revealCorrectAnswers
      allowRetakes
      completionPoints
      endTime
      userCanStart
      userActiveSubmission {
        id
        startedAt
        completedAt
        expiresAt
        isExpired
        autoSubmitted
        score
        maxScore
        scorePercentage
        pointsAwarded
      }
      userActiveSession {
        id
        state
        openAt
        lockAt
        finishAt
        userHasAccess
      }
      userSubmissions {
        id
        startedAt
        completedAt
        expiresAt
        isExpired
        autoSubmitted
        score
        maxScore
        scorePercentage
        pointsAwarded
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;
export const ExternalLinkFieldsFragmentDoc = gql`
    fragment ExternalLinkFields on ExternalLink {
  id
  title
  description
  url
  image {
    ...ImageFields
  }
}
    ${ImageFieldsFragmentDoc}`;
export const LeaderboardEntryFieldsFragmentDoc = gql`
    fragment LeaderboardEntryFields on LeaderboardEntry {
  id
  name
  score
  rank
  tags
}
    `;
export const LeaderboardEntryWithDescriptionFieldsFragmentDoc = gql`
    fragment LeaderboardEntryWithDescriptionFields on LeaderboardEntry {
  id
  name
  description
  score
  rank
  tags
}
    `;
export const LeaderboardConfigFieldsFragmentDoc = gql`
    fragment LeaderboardConfigFields on LeaderboardConfig {
  id
  name
  entityType
  limitMode
  maxEntries
  sortOrder
  isActive
  event {
    id
    name
  }
  filter {
    myChurch
    myTeam
    mySuperTeam
    minScore
    maxScore
    churchId
    country
    churchCategory
    gender
    ageRange {
      min
      max
    }
    teamId
    superTeamId
  }
}
    `;
export const TranslationStatusFragmentDoc = gql`
    fragment TranslationStatus on TranslationFieldStatus {
  languageCode
  fields
}
    `;
export const PredefinedAnswerFieldsFragmentDoc = gql`
    fragment PredefinedAnswerFields on QuizPredefinedAnswer {
  id
  answerText
  description
  answerOrder
  isCorrect
  translationStatus {
    ...TranslationStatus
  }
}
    ${TranslationStatusFragmentDoc}`;
export const QuizQuestionFieldsFragmentDoc = gql`
    fragment QuizQuestionFields on QuizQuestion {
  __typename
  id
  questionText
  description
  image {
    ...ImageFields
  }
  questionOrder
  timeoutSeconds
  points
  bettingEnabled
  bettingMinPercentage
  bettingMaxPercentage
  bettingMinAbsolute
  bettingMaxAbsolute
  bettingMultiplierCorrect
  bettingMultiplierWrong
  translationStatus {
    ...TranslationStatus
  }
  ... on PredefinedQuestion {
    allowMultipleSelection
    answerLabelStyle
    predefinedAnswers {
      ...PredefinedAnswerFields
    }
  }
  ... on NumberQuestion {
    minValue
    maxValue
    stepValue
  }
  ... on OrderingQuestion {
    orderingItems {
      id
      itemText
      correctOrder
    }
  }
  ... on MapPinQuestion {
    scoringMode
    mapImage {
      ...ImageFields
    }
    mapWidth
    mapHeight
    fullPointsRadius
    zeroPointsRadius
    correctPosition {
      x
      y
    }
    correctArea {
      x
      y
    }
  }
}
    ${ImageFieldsFragmentDoc}
${TranslationStatusFragmentDoc}
${PredefinedAnswerFieldsFragmentDoc}`;
export const QuizQuestionUserFieldsFragmentDoc = gql`
    fragment QuizQuestionUserFields on QuizQuestion {
  __typename
  id
  questionText
  description
  image {
    ...ImageFields
  }
  questionOrder
  timeoutSeconds
  bettingEnabled
  bettingMinAbsolute
  bettingMaxAbsolute
  bettingMinPercentage
  bettingMaxPercentage
  ... on PredefinedQuestion {
    allowMultipleSelection
    answerLabelStyle
    predefinedAnswers {
      ...PredefinedAnswerFields
    }
  }
  ... on NumberQuestion {
    minValue
    maxValue
    stepValue
  }
  ... on OrderingQuestion {
    orderingItems {
      id
      itemText
      correctOrder
    }
  }
  ... on MapPinQuestion {
    scoringMode
    mapImage {
      ...ImageFields
    }
    mapWidth
    mapHeight
    fullPointsRadius
    zeroPointsRadius
    correctPosition {
      x
      y
    }
    correctArea {
      x
      y
    }
  }
}
    ${ImageFieldsFragmentDoc}
${PredefinedAnswerFieldsFragmentDoc}`;
export const QuizSubmissionResultFieldsFragmentDoc = gql`
    fragment QuizSubmissionResultFields on QuizSubmission {
  id
  completedAt
  score
  maxScore
  scorePercentage
  pointsAwarded
}
    `;
export const AchievementBadgeFieldsFragmentDoc = gql`
    fragment AchievementBadgeFields on Achievement {
  __typename
  id
  name
  descriptionPending
  descriptionCompleted
  imagePendingObject {
    ...ImageFields
  }
  imageCompletedObject {
    ...ImageFields
  }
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
    ${ImageFieldsFragmentDoc}`;
export const ArchiveProjectFieldsFragmentDoc = gql`
    fragment ArchiveProjectFields on Project {
  id
  name
  startDate
  archivedAt
  achievements {
    ...AchievementBadgeFields
  }
}
    ${AchievementBadgeFieldsFragmentDoc}`;
export const GetMeDocument = gql`
    query GetMe {
  me {
    id
    name
    email
    image {
      url
    }
    membersId
    language
    church {
      id
      name
      country
      category
    }
    gender
    birthdate
    age
    createdAt
    roles {
      id
      role
      scope {
        id
        type
        church {
          id
        }
        team {
          id
        }
        project {
          id
        }
      }
    }
  }
}
    `;

export function useGetMeQuery(options?: Omit<Urql.UseQueryArgs<never, GetMeQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<GetMeQuery, GetMeQueryVariables | undefined>({ query: GetMeDocument, variables: undefined, ...options });
};
export const DeleteAchievementDocument = gql`
    mutation DeleteAchievement($id: ID!) {
  deleteAchievement(id: $id)
}
    `;

export function useDeleteAchievementMutation() {
  return Urql.useMutation<DeleteAchievementMutation, DeleteAchievementMutationVariables>(DeleteAchievementDocument);
};
export const UpdateAchievementDocument = gql`
    mutation UpdateAchievement($id: ID!, $input: UpdateAchievementInput!) {
  updateAchievement(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateAchievementMutation() {
  return Urql.useMutation<UpdateAchievementMutation, UpdateAchievementMutationVariables>(UpdateAchievementDocument);
};
export const UpdateContentAchievementDocument = gql`
    mutation UpdateContentAchievement($id: ID!, $input: UpdateContentAchievementInput!) {
  updateContentAchievement(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateContentAchievementMutation() {
  return Urql.useMutation<UpdateContentAchievementMutation, UpdateContentAchievementMutationVariables>(UpdateContentAchievementDocument);
};
export const UpdateStreakAchievementDocument = gql`
    mutation UpdateStreakAchievement($id: ID!, $input: UpdateStreakAchievementInput!) {
  updateStreakAchievement(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateStreakAchievementMutation() {
  return Urql.useMutation<UpdateStreakAchievementMutation, UpdateStreakAchievementMutationVariables>(UpdateStreakAchievementDocument);
};
export const UpdateQuizAchievementDocument = gql`
    mutation UpdateQuizAchievement($id: ID!, $input: UpdateQuizAchievementInput!) {
  updateQuizAchievement(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateQuizAchievementMutation() {
  return Urql.useMutation<UpdateQuizAchievementMutation, UpdateQuizAchievementMutationVariables>(UpdateQuizAchievementDocument);
};
export const UpdateQuizCountAchievementDocument = gql`
    mutation UpdateQuizCountAchievement($id: ID!, $input: UpdateQuizCountAchievementInput!) {
  updateQuizCountAchievement(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateQuizCountAchievementMutation() {
  return Urql.useMutation<UpdateQuizCountAchievementMutation, UpdateQuizCountAchievementMutationVariables>(UpdateQuizCountAchievementDocument);
};
export const CreateQuizCountAchievementDocument = gql`
    mutation CreateQuizCountAchievement($input: CreateQuizCountAchievementInput!) {
  createQuizCountAchievement(input: $input) {
    id
  }
}
    `;

export function useCreateQuizCountAchievementMutation() {
  return Urql.useMutation<CreateQuizCountAchievementMutation, CreateQuizCountAchievementMutationVariables>(CreateQuizCountAchievementDocument);
};
export const CreateContentAchievementDocument = gql`
    mutation CreateContentAchievement($input: CreateContentAchievementInput!) {
  createContentAchievement(input: $input) {
    id
  }
}
    `;

export function useCreateContentAchievementMutation() {
  return Urql.useMutation<CreateContentAchievementMutation, CreateContentAchievementMutationVariables>(CreateContentAchievementDocument);
};
export const CreateQuizAchievementDocument = gql`
    mutation CreateQuizAchievement($input: CreateQuizAchievementInput!) {
  createQuizAchievement(input: $input) {
    id
  }
}
    `;

export function useCreateQuizAchievementMutation() {
  return Urql.useMutation<CreateQuizAchievementMutation, CreateQuizAchievementMutationVariables>(CreateQuizAchievementDocument);
};
export const CreateStreakAchievementDocument = gql`
    mutation CreateStreakAchievement($input: CreateStreakAchievementInput!) {
  createStreakAchievement(input: $input) {
    id
  }
}
    `;

export function useCreateStreakAchievementMutation() {
  return Urql.useMutation<CreateStreakAchievementMutation, CreateStreakAchievementMutationVariables>(CreateStreakAchievementDocument);
};
export const CreateSimpleAchievementDocument = gql`
    mutation CreateSimpleAchievement($input: CreateSimpleAchievementInput!) {
  createSimpleAchievement(input: $input) {
    id
  }
}
    `;

export function useCreateSimpleAchievementMutation() {
  return Urql.useMutation<CreateSimpleAchievementMutation, CreateSimpleAchievementMutationVariables>(CreateSimpleAchievementDocument);
};
export const ReorderAchievementsDocument = gql`
    mutation ReorderAchievements($projectId: ID!, $achievementIds: [ID!]!) {
  reorderAchievements(projectId: $projectId, achievementIds: $achievementIds) {
    id
  }
}
    `;

export function useReorderAchievementsMutation() {
  return Urql.useMutation<ReorderAchievementsMutation, ReorderAchievementsMutationVariables>(ReorderAchievementsDocument);
};
export const RetryBulkJobDocument = gql`
    mutation RetryBulkJob($id: ID!) {
  retryBulkJob(id: $id) {
    id
    operationType
    status
  }
}
    `;

export function useRetryBulkJobMutation() {
  return Urql.useMutation<RetryBulkJobMutation, RetryBulkJobMutationVariables>(RetryBulkJobDocument);
};
export const MarkAchievementCelebratedDocument = gql`
    mutation MarkAchievementCelebrated($achievementId: ID!) {
  markAchievementCelebrated(achievementId: $achievementId)
}
    `;

export function useMarkAchievementCelebratedMutation() {
  return Urql.useMutation<MarkAchievementCelebratedMutation, MarkAchievementCelebratedMutationVariables>(MarkAchievementCelebratedDocument);
};
export const DeleteChallengeDocument = gql`
    mutation DeleteChallenge($id: ID!) {
  deleteChallenge(id: $id)
}
    `;

export function useDeleteChallengeMutation() {
  return Urql.useMutation<DeleteChallengeMutation, DeleteChallengeMutationVariables>(DeleteChallengeDocument);
};
export const UpdateChallengeDocument = gql`
    mutation UpdateChallenge($id: ID!, $input: UpdateChallengeInput!) {
  updateChallenge(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateChallengeMutation() {
  return Urql.useMutation<UpdateChallengeMutation, UpdateChallengeMutationVariables>(UpdateChallengeDocument);
};
export const CreateChallengeDocument = gql`
    mutation CreateChallenge($projectId: ID!, $eventId: ID, $input: CreateChallengeInput!) {
  createChallenge(projectId: $projectId, eventId: $eventId, input: $input) {
    id
  }
}
    `;

export function useCreateChallengeMutation() {
  return Urql.useMutation<CreateChallengeMutation, CreateChallengeMutationVariables>(CreateChallengeDocument);
};
export const BulkEnrollUsersInChallengeDocument = gql`
    mutation BulkEnrollUsersInChallenge($challengeId: ID!, $target: EnrollmentTargetInput!) {
  bulkEnrollUsersInChallenge(challengeId: $challengeId, target: $target) {
    id
  }
}
    `;

export function useBulkEnrollUsersInChallengeMutation() {
  return Urql.useMutation<BulkEnrollUsersInChallengeMutation, BulkEnrollUsersInChallengeMutationVariables>(BulkEnrollUsersInChallengeDocument);
};
export const EnrollInChallengeDocument = gql`
    mutation EnrollInChallenge($challengeId: ID!) {
  enrollInChallenge(challengeId: $challengeId) {
    id
    userEnrolledAt
  }
}
    `;

export function useEnrollInChallengeMutation() {
  return Urql.useMutation<EnrollInChallengeMutation, EnrollInChallengeMutationVariables>(EnrollInChallengeDocument);
};
export const AcceptConsentDocument = gql`
    mutation AcceptConsent($consentId: ID!) {
  acceptConsent(consentId: $consentId) {
    id
    action
    actionDate
  }
}
    `;

export function useAcceptConsentMutation() {
  return Urql.useMutation<AcceptConsentMutation, AcceptConsentMutationVariables>(AcceptConsentDocument);
};
export const RejectConsentDocument = gql`
    mutation RejectConsent($consentId: ID!) {
  rejectConsent(consentId: $consentId) {
    id
    action
    actionDate
  }
}
    `;

export function useRejectConsentMutation() {
  return Urql.useMutation<RejectConsentMutation, RejectConsentMutationVariables>(RejectConsentDocument);
};
export const CreateConsentDocument = gql`
    mutation CreateConsent($key: String!, $title: String!, $shortText: String, $body: String!, $url: String, $publishedAt: DateTime, $isRemote: Boolean, $isRequired: Boolean, $managedBy: String, $projectId: ID) {
  createConsent(
    key: $key
    title: $title
    shortText: $shortText
    body: $body
    url: $url
    publishedAt: $publishedAt
    isRemote: $isRemote
    isRequired: $isRequired
    managedBy: $managedBy
    projectId: $projectId
  ) {
    id
    key
    version
    title
  }
}
    `;

export function useCreateConsentMutation() {
  return Urql.useMutation<CreateConsentMutation, CreateConsentMutationVariables>(CreateConsentDocument);
};
export const UpdateConsentDocument = gql`
    mutation UpdateConsent($id: ID!, $title: String, $shortText: String, $body: String, $url: String, $publishedAt: DateTime, $managedBy: String, $isRequired: Boolean) {
  updateConsent(
    id: $id
    title: $title
    shortText: $shortText
    body: $body
    url: $url
    publishedAt: $publishedAt
    managedBy: $managedBy
    isRequired: $isRequired
  ) {
    id
    key
    version
    title
  }
}
    `;

export function useUpdateConsentMutation() {
  return Urql.useMutation<UpdateConsentMutation, UpdateConsentMutationVariables>(UpdateConsentDocument);
};
export const ArchiveConsentDocument = gql`
    mutation ArchiveConsent($id: ID!) {
  archiveConsent(id: $id) {
    id
    archivedAt
  }
}
    `;

export function useArchiveConsentMutation() {
  return Urql.useMutation<ArchiveConsentMutation, ArchiveConsentMutationVariables>(ArchiveConsentDocument);
};
export const UnarchiveConsentDocument = gql`
    mutation UnarchiveConsent($id: ID!) {
  unarchiveConsent(id: $id) {
    id
    archivedAt
  }
}
    `;

export function useUnarchiveConsentMutation() {
  return Urql.useMutation<UnarchiveConsentMutation, UnarchiveConsentMutationVariables>(UnarchiveConsentDocument);
};
export const DeleteEventDocument = gql`
    mutation DeleteEvent($id: ID!) {
  deleteEvent(id: $id)
}
    `;

export function useDeleteEventMutation() {
  return Urql.useMutation<DeleteEventMutation, DeleteEventMutationVariables>(DeleteEventDocument);
};
export const UpdateEventDocument = gql`
    mutation UpdateEvent($id: ID!, $input: UpdateEventInput!) {
  updateEvent(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateEventMutation() {
  return Urql.useMutation<UpdateEventMutation, UpdateEventMutationVariables>(UpdateEventDocument);
};
export const CreateEventDocument = gql`
    mutation CreateEvent($projectId: ID!, $input: CreateEventInput!) {
  createEvent(projectId: $projectId, input: $input) {
    id
  }
}
    `;

export function useCreateEventMutation() {
  return Urql.useMutation<CreateEventMutation, CreateEventMutationVariables>(CreateEventDocument);
};
export const CreateExternalLinkDocument = gql`
    mutation CreateExternalLink($input: CreateExternalLinkInput!) {
  createExternalLink(input: $input) {
    id
  }
}
    `;

export function useCreateExternalLinkMutation() {
  return Urql.useMutation<CreateExternalLinkMutation, CreateExternalLinkMutationVariables>(CreateExternalLinkDocument);
};
export const UpdateExternalLinkDocument = gql`
    mutation UpdateExternalLink($id: ID!, $input: UpdateExternalLinkInput!) {
  updateExternalLink(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateExternalLinkMutation() {
  return Urql.useMutation<UpdateExternalLinkMutation, UpdateExternalLinkMutationVariables>(UpdateExternalLinkDocument);
};
export const DeleteExternalLinkDocument = gql`
    mutation DeleteExternalLink($id: ID!) {
  deleteExternalLink(id: $id)
}
    `;

export function useDeleteExternalLinkMutation() {
  return Urql.useMutation<DeleteExternalLinkMutation, DeleteExternalLinkMutationVariables>(DeleteExternalLinkDocument);
};
export const ReorderExternalLinksDocument = gql`
    mutation ReorderExternalLinks($projectId: ID!, $linkIds: [ID!]!) {
  reorderExternalLinks(projectId: $projectId, linkIds: $linkIds) {
    id
  }
}
    `;

export function useReorderExternalLinksMutation() {
  return Urql.useMutation<ReorderExternalLinksMutation, ReorderExternalLinksMutationVariables>(ReorderExternalLinksDocument);
};
export const SubmitFeedbackDocument = gql`
    mutation SubmitFeedback($input: SubmitFeedbackInput!) {
  submitFeedback(input: $input) {
    id
  }
}
    `;

export function useSubmitFeedbackMutation() {
  return Urql.useMutation<SubmitFeedbackMutation, SubmitFeedbackMutationVariables>(SubmitFeedbackDocument);
};
export const DeleteFeedbackDocument = gql`
    mutation DeleteFeedback($id: ID!) {
  deleteFeedback(id: $id)
}
    `;

export function useDeleteFeedbackMutation() {
  return Urql.useMutation<DeleteFeedbackMutation, DeleteFeedbackMutationVariables>(DeleteFeedbackDocument);
};
export const ForwardFeedbackToDeskDocument = gql`
    mutation ForwardFeedbackToDesk($feedbackId: ID!, $destination: ForwardDestination!) {
  forwardFeedbackToDesk(feedbackId: $feedbackId, destination: $destination)
}
    `;

export function useForwardFeedbackToDeskMutation() {
  return Urql.useMutation<ForwardFeedbackToDeskMutation, ForwardFeedbackToDeskMutationVariables>(ForwardFeedbackToDeskDocument);
};
export const MarkFeedbackHandledDocument = gql`
    mutation MarkFeedbackHandled($feedbackId: ID!) {
  markFeedbackHandled(feedbackId: $feedbackId) {
    id
    handledAt
  }
}
    `;

export function useMarkFeedbackHandledMutation() {
  return Urql.useMutation<MarkFeedbackHandledMutation, MarkFeedbackHandledMutationVariables>(MarkFeedbackHandledDocument);
};
export const CreateLeaderboardConfigDocument = gql`
    mutation CreateLeaderboardConfig($input: CreateLeaderboardConfigInput!) {
  createLeaderboardConfig(input: $input) {
    id
  }
}
    `;

export function useCreateLeaderboardConfigMutation() {
  return Urql.useMutation<CreateLeaderboardConfigMutation, CreateLeaderboardConfigMutationVariables>(CreateLeaderboardConfigDocument);
};
export const UpdateLeaderboardConfigDocument = gql`
    mutation UpdateLeaderboardConfig($id: ID!, $input: UpdateLeaderboardConfigInput!) {
  updateLeaderboardConfig(id: $id, input: $input) {
    ...LeaderboardConfigFields
  }
}
    ${LeaderboardConfigFieldsFragmentDoc}`;

export function useUpdateLeaderboardConfigMutation() {
  return Urql.useMutation<UpdateLeaderboardConfigMutation, UpdateLeaderboardConfigMutationVariables>(UpdateLeaderboardConfigDocument);
};
export const DeleteLeaderboardConfigDocument = gql`
    mutation DeleteLeaderboardConfig($id: ID!) {
  deleteLeaderboardConfig(id: $id)
}
    `;

export function useDeleteLeaderboardConfigMutation() {
  return Urql.useMutation<DeleteLeaderboardConfigMutation, DeleteLeaderboardConfigMutationVariables>(DeleteLeaderboardConfigDocument);
};
export const CreateProjectDocument = gql`
    mutation CreateProject($input: CreateProjectInput!) {
  createProject(input: $input) {
    id
  }
}
    `;

export function useCreateProjectMutation() {
  return Urql.useMutation<CreateProjectMutation, CreateProjectMutationVariables>(CreateProjectDocument);
};
export const UpdateProjectDocument = gql`
    mutation UpdateProject($id: ID!, $input: UpdateProjectInput!) {
  updateProject(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateProjectMutation() {
  return Urql.useMutation<UpdateProjectMutation, UpdateProjectMutationVariables>(UpdateProjectDocument);
};
export const DeleteProjectDocument = gql`
    mutation DeleteProject($id: ID!) {
  deleteProject(id: $id)
}
    `;

export function useDeleteProjectMutation() {
  return Urql.useMutation<DeleteProjectMutation, DeleteProjectMutationVariables>(DeleteProjectDocument);
};
export const RegisterPushSubscriptionDocument = gql`
    mutation RegisterPushSubscription($input: RegisterPushSubscriptionInput!) {
  registerPushSubscription(input: $input) {
    id
    createdAt
  }
}
    `;

export function useRegisterPushSubscriptionMutation() {
  return Urql.useMutation<RegisterPushSubscriptionMutation, RegisterPushSubscriptionMutationVariables>(RegisterPushSubscriptionDocument);
};
export const UnregisterPushSubscriptionDocument = gql`
    mutation UnregisterPushSubscription($endpoint: String!) {
  unregisterPushSubscription(endpoint: $endpoint)
}
    `;

export function useUnregisterPushSubscriptionMutation() {
  return Urql.useMutation<UnregisterPushSubscriptionMutation, UnregisterPushSubscriptionMutationVariables>(UnregisterPushSubscriptionDocument);
};
export const CreateQuizDocument = gql`
    mutation CreateQuiz($input: CreateQuizInput!) {
  createQuiz(input: $input) {
    id
    name
  }
}
    `;

export function useCreateQuizMutation() {
  return Urql.useMutation<CreateQuizMutation, CreateQuizMutationVariables>(CreateQuizDocument);
};
export const UpdateQuizDocument = gql`
    mutation UpdateQuiz($id: ID!, $input: UpdateQuizInput!) {
  updateQuiz(id: $id, input: $input) {
    id
    name
  }
}
    `;

export function useUpdateQuizMutation() {
  return Urql.useMutation<UpdateQuizMutation, UpdateQuizMutationVariables>(UpdateQuizDocument);
};
export const AddQuizQuestionDocument = gql`
    mutation AddQuizQuestion($quizId: ID!, $input: CreateQuizQuestionInput!) {
  addQuizQuestion(quizId: $quizId, input: $input) {
    ...QuizQuestionFields
  }
}
    ${QuizQuestionFieldsFragmentDoc}`;

export function useAddQuizQuestionMutation() {
  return Urql.useMutation<AddQuizQuestionMutation, AddQuizQuestionMutationVariables>(AddQuizQuestionDocument);
};
export const UpdateQuizQuestionDocument = gql`
    mutation UpdateQuizQuestion($id: ID!, $input: UpdateQuizQuestionInput!) {
  updateQuizQuestion(id: $id, input: $input) {
    ...QuizQuestionFields
  }
}
    ${QuizQuestionFieldsFragmentDoc}`;

export function useUpdateQuizQuestionMutation() {
  return Urql.useMutation<UpdateQuizQuestionMutation, UpdateQuizQuestionMutationVariables>(UpdateQuizQuestionDocument);
};
export const DeleteQuizQuestionDocument = gql`
    mutation DeleteQuizQuestion($id: ID!) {
  deleteQuizQuestion(id: $id)
}
    `;

export function useDeleteQuizQuestionMutation() {
  return Urql.useMutation<DeleteQuizQuestionMutation, DeleteQuizQuestionMutationVariables>(DeleteQuizQuestionDocument);
};
export const UpdateQuizSessionDocument = gql`
    mutation UpdateQuizSession($id: ID!, $input: UpdateQuizSessionInput!) {
  updateQuizSession(id: $id, input: $input) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    accessCount
    createdBy {
      id
      name
    }
  }
}
    `;

export function useUpdateQuizSessionMutation() {
  return Urql.useMutation<UpdateQuizSessionMutation, UpdateQuizSessionMutationVariables>(UpdateQuizSessionDocument);
};
export const DeleteQuizSessionDocument = gql`
    mutation DeleteQuizSession($id: ID!) {
  deleteQuizSession(id: $id)
}
    `;

export function useDeleteQuizSessionMutation() {
  return Urql.useMutation<DeleteQuizSessionMutation, DeleteQuizSessionMutationVariables>(DeleteQuizSessionDocument);
};
export const CreateQuizSessionDocument = gql`
    mutation CreateQuizSession($input: CreateQuizSessionInput!) {
  createQuizSession(input: $input) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    quiz {
      id
      name
    }
  }
}
    `;

export function useCreateQuizSessionMutation() {
  return Urql.useMutation<CreateQuizSessionMutation, CreateQuizSessionMutationVariables>(CreateQuizSessionDocument);
};
export const OpenQuizSessionDocument = gql`
    mutation OpenQuizSession($id: ID!) {
  openQuizSession(id: $id) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    accessCount
    quiz {
      id
      name
    }
    createdBy {
      id
      name
    }
  }
}
    `;

export function useOpenQuizSessionMutation() {
  return Urql.useMutation<OpenQuizSessionMutation, OpenQuizSessionMutationVariables>(OpenQuizSessionDocument);
};
export const GrantQuizSessionAccessDocument = gql`
    mutation GrantQuizSessionAccess($input: GrantQuizSessionAccessInput!) {
  grantQuizSessionAccess(input: $input)
}
    `;

export function useGrantQuizSessionAccessMutation() {
  return Urql.useMutation<GrantQuizSessionAccessMutation, GrantQuizSessionAccessMutationVariables>(GrantQuizSessionAccessDocument);
};
export const GrantQuizSessionAccessAsyncDocument = gql`
    mutation GrantQuizSessionAccessAsync($input: GrantQuizSessionAccessInput!) {
  grantQuizSessionAccessAsync(input: $input) {
    id
    operationType
    status
    totalCount
    successCount
    errorMessage
  }
}
    `;

export function useGrantQuizSessionAccessAsyncMutation() {
  return Urql.useMutation<GrantQuizSessionAccessAsyncMutation, GrantQuizSessionAccessAsyncMutationVariables>(GrantQuizSessionAccessAsyncDocument);
};
export const LockQuizSessionDocument = gql`
    mutation LockQuizSession($id: ID!) {
  lockQuizSession(id: $id) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    accessCount
    quiz {
      id
      name
    }
    createdBy {
      id
      name
    }
  }
}
    `;

export function useLockQuizSessionMutation() {
  return Urql.useMutation<LockQuizSessionMutation, LockQuizSessionMutationVariables>(LockQuizSessionDocument);
};
export const ReopenQuizSessionDocument = gql`
    mutation ReopenQuizSession($id: ID!) {
  reopenQuizSession(id: $id) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    accessCount
    quiz {
      id
      name
    }
    createdBy {
      id
      name
    }
  }
}
    `;

export function useReopenQuizSessionMutation() {
  return Urql.useMutation<ReopenQuizSessionMutation, ReopenQuizSessionMutationVariables>(ReopenQuizSessionDocument);
};
export const FinishQuizSessionDocument = gql`
    mutation FinishQuizSession($id: ID!) {
  finishQuizSession(id: $id) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    accessCount
    quiz {
      id
      name
    }
    createdBy {
      id
      name
    }
  }
}
    `;

export function useFinishQuizSessionMutation() {
  return Urql.useMutation<FinishQuizSessionMutation, FinishQuizSessionMutationVariables>(FinishQuizSessionDocument);
};
export const StartQuizSessionDocument = gql`
    mutation StartQuizSession($sessionId: ID!) {
  startQuizSession(sessionId: $sessionId) {
    id
    startedAt
    expiresAt
    isExpired
    questionOrder
    orderedQuestions {
      ...QuizQuestionUserFields
    }
    quiz {
      id
      name
      timeoutSeconds
    }
  }
}
    ${QuizQuestionUserFieldsFragmentDoc}`;

export function useStartQuizSessionMutation() {
  return Urql.useMutation<StartQuizSessionMutation, StartQuizSessionMutationVariables>(StartQuizSessionDocument);
};
export const SubmitQuizAnswerDocument = gql`
    mutation SubmitQuizAnswer($submissionId: ID!, $input: SubmitQuizAnswerInput!) {
  submitQuizAnswer(submissionId: $submissionId, input: $input) {
    __typename
    id
    answeredAt
    timeSpentSeconds
    betAmount
    isCorrect
    question {
      id
    }
    ... on PredefinedResponse {
      selectedAnswerIds
      selectedAnswers {
        id
        answerText
        isCorrect
      }
    }
    ... on OrderingResponse {
      submittedOrder
    }
    ... on NumberResponse {
      numberResponse
    }
    ... on FreeTextResponse {
      textResponse
    }
    ... on MapPinResponse {
      submittedPosition {
        x
        y
      }
      distance
      pointsEarned
    }
  }
}
    `;

export function useSubmitQuizAnswerMutation() {
  return Urql.useMutation<SubmitQuizAnswerMutation, SubmitQuizAnswerMutationVariables>(SubmitQuizAnswerDocument);
};
export const UpdateQuizAnswerDocument = gql`
    mutation UpdateQuizAnswer($responseId: ID!, $input: UpdateQuizAnswerInput!) {
  updateQuizAnswer(responseId: $responseId, input: $input) {
    __typename
    id
    betAmount
    isCorrect
    ... on OrderingResponse {
      submittedOrder
    }
    ... on MapPinResponse {
      submittedPosition {
        x
        y
      }
      distance
      pointsEarned
    }
  }
}
    `;

export function useUpdateQuizAnswerMutation() {
  return Urql.useMutation<UpdateQuizAnswerMutation, UpdateQuizAnswerMutationVariables>(UpdateQuizAnswerDocument);
};
export const FinalizeQuizDocument = gql`
    mutation FinalizeQuiz($submissionId: ID!) {
  finalizeQuiz(submissionId: $submissionId) {
    ...QuizSubmissionResultFields
  }
}
    ${QuizSubmissionResultFieldsFragmentDoc}`;

export function useFinalizeQuizMutation() {
  return Urql.useMutation<FinalizeQuizMutation, FinalizeQuizMutationVariables>(FinalizeQuizDocument);
};
export const AssignRoleDocument = gql`
    mutation AssignRole($input: AssignRoleInput!) {
  assignRole(input: $input) {
    id
    role
    scope {
      id
      type
    }
  }
}
    `;

export function useAssignRoleMutation() {
  return Urql.useMutation<AssignRoleMutation, AssignRoleMutationVariables>(AssignRoleDocument);
};
export const RevokeRoleDocument = gql`
    mutation RevokeRole($input: RevokeRoleInput!) {
  revokeRole(input: $input)
}
    `;

export function useRevokeRoleMutation() {
  return Urql.useMutation<RevokeRoleMutation, RevokeRoleMutationVariables>(RevokeRoleDocument);
};
export const CreateSuperTeamDocument = gql`
    mutation CreateSuperTeam($projectId: ID!, $input: CreateSuperTeamInput!) {
  createSuperTeam(projectId: $projectId, input: $input) {
    id
  }
}
    `;

export function useCreateSuperTeamMutation() {
  return Urql.useMutation<CreateSuperTeamMutation, CreateSuperTeamMutationVariables>(CreateSuperTeamDocument);
};
export const UpdateSuperTeamDocument = gql`
    mutation UpdateSuperTeam($id: ID!, $input: UpdateSuperTeamInput!) {
  updateSuperTeam(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateSuperTeamMutation() {
  return Urql.useMutation<UpdateSuperTeamMutation, UpdateSuperTeamMutationVariables>(UpdateSuperTeamDocument);
};
export const DeleteSuperTeamDocument = gql`
    mutation DeleteSuperTeam($id: ID!) {
  deleteSuperTeam(id: $id)
}
    `;

export function useDeleteSuperTeamMutation() {
  return Urql.useMutation<DeleteSuperTeamMutation, DeleteSuperTeamMutationVariables>(DeleteSuperTeamDocument);
};
export const AssignTeamsToSuperTeamDocument = gql`
    mutation AssignTeamsToSuperTeam($superTeamId: ID!, $teamIds: [ID!]!) {
  assignTeamsToSuperTeam(superTeamId: $superTeamId, teamIds: $teamIds) {
    id
  }
}
    `;

export function useAssignTeamsToSuperTeamMutation() {
  return Urql.useMutation<AssignTeamsToSuperTeamMutation, AssignTeamsToSuperTeamMutationVariables>(AssignTeamsToSuperTeamDocument);
};
export const CreateTeamDocument = gql`
    mutation CreateTeam($projectId: ID!, $input: CreateTeamInput!) {
  createTeam(projectId: $projectId, input: $input) {
    id
  }
}
    `;

export function useCreateTeamMutation() {
  return Urql.useMutation<CreateTeamMutation, CreateTeamMutationVariables>(CreateTeamDocument);
};
export const UpdateTeamDocument = gql`
    mutation UpdateTeam($id: ID!, $input: UpdateTeamInput!) {
  updateTeam(id: $id, input: $input) {
    id
  }
}
    `;

export function useUpdateTeamMutation() {
  return Urql.useMutation<UpdateTeamMutation, UpdateTeamMutationVariables>(UpdateTeamDocument);
};
export const DeleteTeamDocument = gql`
    mutation DeleteTeam($id: ID!) {
  deleteTeam(id: $id)
}
    `;

export function useDeleteTeamMutation() {
  return Urql.useMutation<DeleteTeamMutation, DeleteTeamMutationVariables>(DeleteTeamDocument);
};
export const AddTeamMembersDocument = gql`
    mutation AddTeamMembers($teamId: ID!, $userIds: [ID!]!, $force: Boolean) {
  addTeamMembers(teamId: $teamId, userIds: $userIds, force: $force) {
    id
  }
}
    `;

export function useAddTeamMembersMutation() {
  return Urql.useMutation<AddTeamMembersMutation, AddTeamMembersMutationVariables>(AddTeamMembersDocument);
};
export const RemoveTeamMembersDocument = gql`
    mutation RemoveTeamMembers($teamId: ID!, $userIds: [ID!]!) {
  removeTeamMembers(teamId: $teamId, userIds: $userIds) {
    id
  }
}
    `;

export function useRemoveTeamMembersMutation() {
  return Urql.useMutation<RemoveTeamMembersMutation, RemoveTeamMembersMutationVariables>(RemoveTeamMembersDocument);
};
export const RegenerateJoinCodeDocument = gql`
    mutation RegenerateJoinCode($teamId: ID!) {
  regenerateJoinCode(teamId: $teamId) {
    id
    joinCode
  }
}
    `;

export function useRegenerateJoinCodeMutation() {
  return Urql.useMutation<RegenerateJoinCodeMutation, RegenerateJoinCodeMutationVariables>(RegenerateJoinCodeDocument);
};
export const AssignTeamLeadDocument = gql`
    mutation AssignTeamLead($teamId: ID!, $userId: ID!) {
  assignTeamLead(teamId: $teamId, userId: $userId) {
    id
  }
}
    `;

export function useAssignTeamLeadMutation() {
  return Urql.useMutation<AssignTeamLeadMutation, AssignTeamLeadMutationVariables>(AssignTeamLeadDocument);
};
export const AdminExternalContentsDocument = gql`
    query AdminExternalContents($filter: ExternalContentFilter!, $sortBy: ExternalContentSortBy, $first: Int, $after: String) {
  externalContents(filter: $filter, sortBy: $sortBy, first: $first, after: $after) {
    edges {
      node {
        id
        planId
        taskId
        contentId
        contentType
        publishedAt
        source
        title
        translations {
          languageCode
          title
        }
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}
    `;

export function useAdminExternalContentsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminExternalContentsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminExternalContentsQuery, AdminExternalContentsQueryVariables | undefined>({ query: AdminExternalContentsDocument, variables: undefined, ...options });
};
export const AdminProjectQuizzesDocument = gql`
    query AdminProjectQuizzes($projectId: ID!) {
  quizzes(filter: {projectId: $projectId}, first: 100) {
    edges {
      node {
        id
        name
      }
    }
  }
}
    `;

export function useAdminProjectQuizzesQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectQuizzesQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectQuizzesQuery, AdminProjectQuizzesQueryVariables | undefined>({ query: AdminProjectQuizzesDocument, variables: undefined, ...options });
};
export const BulkJobDocument = gql`
    query BulkJob($id: ID!) {
  bulkJob(id: $id) {
    id
    status
    totalCount
    successCount
    failureCount
    errorMessage
  }
}
    `;

export function useBulkJobQuery(options?: Omit<Urql.UseQueryArgs<never, BulkJobQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<BulkJobQuery, BulkJobQueryVariables | undefined>({ query: BulkJobDocument, variables: undefined, ...options });
};
export const ConsentGateDocument = gql`
    query ConsentGate {
  me {
    consentStatus {
      pendingConsents {
        id
        isRequired
        managementType
      }
      rejectedConsents {
        id
        consent {
          id
          isRequired
          managementType
        }
      }
    }
  }
}
    `;

export function useConsentGateQuery(options?: Omit<Urql.UseQueryArgs<never, ConsentGateQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ConsentGateQuery, ConsentGateQueryVariables | undefined>({ query: ConsentGateDocument, variables: undefined, ...options });
};
export const GetFirebaseTokenDocument = gql`
    query GetFirebaseToken {
  firebaseToken {
    token
    expiresIn
  }
}
    `;

export function useGetFirebaseTokenQuery(options?: Omit<Urql.UseQueryArgs<never, GetFirebaseTokenQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<GetFirebaseTokenQuery, GetFirebaseTokenQueryVariables | undefined>({ query: GetFirebaseTokenDocument, variables: undefined, ...options });
};
export const ChallengePageDocument = gql`
    query ChallengePage($challengeId: ID!) {
  myCurrentProject {
    myPoints
  }
  challenge(id: $challengeId) {
    __typename
    id
    name
    description
    requiresTeamMembership
    requiresSuperTeamMembership
    userEnrolledAt
    userCompletedAt
    ... on SimpleChallenge {
      allowSelfCompletion
    }
    ... on PluginChallenge {
      pluginChallengeId
    }
    ... on ExternalChallenge {
      url
    }
    ... on QuizChallenge {
      quiz {
        id
        name
        description
        timeoutSeconds
        randomizeQuestions
        revealCorrectAnswers
        allowRetakes
        completionPoints
        endTime
        userCanStart
        userAvailableBetPoints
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
          isExpired
          score
          maxScore
          scorePercentage
          pointsAwarded
          orderedQuestions {
            ...QuizQuestionUserFields
          }
          responses {
            __typename
            id
            answeredAt
            timeSpentSeconds
            betAmount
            pointsEarned
            isCorrect
            settledBetMultiplier
            question {
              id
            }
            ... on FreeTextResponse {
              textResponse
            }
            ... on JsonResponse {
              jsonResponse
            }
            ... on NumberResponse {
              numberResponse
            }
            ... on PredefinedResponse {
              selectedAnswers {
                id
                answerText
                answerOrder
                isCorrect
              }
            }
            ... on OrderingResponse {
              submittedOrder
            }
            ... on MapPinResponse {
              submittedPosition {
                x
                y
              }
              distance
            }
          }
        }
      }
    }
  }
}
    ${QuizQuestionUserFieldsFragmentDoc}`;

export function useChallengePageQuery(options?: Omit<Urql.UseQueryArgs<never, ChallengePageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ChallengePageQuery, ChallengePageQueryVariables | undefined>({ query: ChallengePageDocument, variables: undefined, ...options });
};
export const ActiveChallengesPageDocument = gql`
    query ActiveChallengesPage {
  myCurrentProject {
    myTeam {
      joinCode
    }
    activeChallenges {
      ...ChallengeFields
    }
  }
}
    ${ChallengeFieldsFragmentDoc}`;

export function useActiveChallengesPageQuery(options?: Omit<Urql.UseQueryArgs<never, ActiveChallengesPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ActiveChallengesPageQuery, ActiveChallengesPageQueryVariables | undefined>({ query: ActiveChallengesPageDocument, variables: undefined, ...options });
};
export const CompletedChallengesPageDocument = gql`
    query CompletedChallengesPage {
  myCurrentProject {
    completedChallenges {
      ...ChallengeFields
    }
  }
}
    ${ChallengeFieldsFragmentDoc}`;

export function useCompletedChallengesPageQuery(options?: Omit<Urql.UseQueryArgs<never, CompletedChallengesPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<CompletedChallengesPageQuery, CompletedChallengesPageQueryVariables | undefined>({ query: CompletedChallengesPageDocument, variables: undefined, ...options });
};
export const ProfilePageDocument = gql`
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
        body {
          html
        }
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
    infoMessage {
      markdown
      html
    }
    infoMessageStart
    infoMessageEnd
    branding {
      ...BrandingFields
    }
    achievements {
      ...AchievementBadgeFields
    }
    externalLinks {
      ...ExternalLinkFields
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
        image {
          url
          blurhash
        }
      }
    }
  }
}
    ${BrandingFieldsFragmentDoc}
${AchievementBadgeFieldsFragmentDoc}
${ExternalLinkFieldsFragmentDoc}`;

export function useProfilePageQuery(options?: Omit<Urql.UseQueryArgs<never, ProfilePageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ProfilePageQuery, ProfilePageQueryVariables | undefined>({ query: ProfilePageDocument, variables: undefined, ...options });
};
export const ProjectArchiveDocument = gql`
    query ProjectArchive {
  me {
    id
    projects {
      ...ArchiveProjectFields
    }
  }
  myCurrentProject {
    ...ArchiveProjectFields
  }
}
    ${ArchiveProjectFieldsFragmentDoc}`;

export function useProjectArchiveQuery(options?: Omit<Urql.UseQueryArgs<never, ProjectArchiveQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ProjectArchiveQuery, ProjectArchiveQueryVariables | undefined>({ query: ProjectArchiveDocument, variables: undefined, ...options });
};
export const ConsentsPageDocument = gql`
    query ConsentsPage {
  me {
    consentStatus {
      pendingConsents {
        __typename
        id
        key
        version
        title
        body {
          html
        }
        shortText
        publishedAt
        managedBy
        managementType
        isRequired
        url
      }
      acceptedConsents {
        __typename
        id
        consent {
          id
          title
          body {
            html
          }
          shortText
          managedBy
          managementType
          isRequired
          url
        }
        action
        actionDate
      }
      rejectedConsents {
        __typename
        id
        consent {
          id
          title
          body {
            html
          }
          shortText
          managedBy
          managementType
          isRequired
          url
        }
        action
        actionDate
      }
    }
  }
}
    `;

export function useConsentsPageQuery(options?: Omit<Urql.UseQueryArgs<never, ConsentsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ConsentsPageQuery, ConsentsPageQueryVariables | undefined>({ query: ConsentsPageDocument, variables: undefined, ...options });
};
export const StandingsPageDocument = gql`
    query StandingsPage {
  myCurrentProject {
    id
    myTeam {
      id
    }
    leaderboards {
      id
      name
      leaderboard {
        totalCount
        edges {
          node {
            ...LeaderboardEntryWithDescriptionFields
          }
        }
        me {
          ...LeaderboardEntryWithDescriptionFields
        }
        nearestChurchRivals {
          ...LeaderboardEntryWithDescriptionFields
        }
      }
    }
  }
}
    ${LeaderboardEntryWithDescriptionFieldsFragmentDoc}`;

export function useStandingsPageQuery(options?: Omit<Urql.UseQueryArgs<never, StandingsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<StandingsPageQuery, StandingsPageQueryVariables | undefined>({ query: StandingsPageDocument, variables: undefined, ...options });
};
export const StandingsUnitPageDocument = gql`
    query StandingsUnitPage {
  myCurrentProject {
    id
    myTeam {
      id
      name
      memberLeaderboard {
        ...LeaderboardEntryFields
      }
      superTeam {
        id
        name
        color
        image {
          url
          blurhash
        }
      }
    }
  }
}
    ${LeaderboardEntryFieldsFragmentDoc}`;

export function useStandingsUnitPageQuery(options?: Omit<Urql.UseQueryArgs<never, StandingsUnitPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<StandingsUnitPageQuery, StandingsUnitPageQueryVariables | undefined>({ query: StandingsUnitPageDocument, variables: undefined, ...options });
};
export const VapidPublicKeyDocument = gql`
    query VapidPublicKey {
  vapidPublicKey
}
    `;

export function useVapidPublicKeyQuery(options?: Omit<Urql.UseQueryArgs<never, VapidPublicKeyQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<VapidPublicKeyQuery, VapidPublicKeyQueryVariables | undefined>({ query: VapidPublicKeyDocument, variables: undefined, ...options });
};
export const AdminQuizSessionsDocument = gql`
    query AdminQuizSessions($quizId: ID!, $state: QuizSessionState) {
  quizSessions(quizId: $quizId, state: $state) {
    id
    name
    state
    openAt
    lockAt
    finishAt
    createdAt
    accessCount
    submissionCount
    createdBy {
      id
      name
    }
  }
}
    `;

export function useAdminQuizSessionsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminQuizSessionsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminQuizSessionsQuery, AdminQuizSessionsQueryVariables | undefined>({ query: AdminQuizSessionsDocument, variables: undefined, ...options });
};
export const QuizDetailsDocument = gql`
    query QuizDetails($id: ID!) {
  quiz(id: $id) {
    id
    name
    challenge {
      id
    }
    project {
      id
    }
  }
}
    `;

export function useQuizDetailsQuery(options?: Omit<Urql.UseQueryArgs<never, QuizDetailsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<QuizDetailsQuery, QuizDetailsQueryVariables | undefined>({ query: QuizDetailsDocument, variables: undefined, ...options });
};
export const AdminExternalContentEventsDocument = gql`
    query AdminExternalContentEvents($userId: ID!, $externalContentId: ID!) {
  adminExternalContentEvents(
    userId: $userId
    externalContentId: $externalContentId
  ) {
    id
    taskId
    planId
    source
    receivedAt
    consumedAt
    contentProgress
  }
}
    `;

export function useAdminExternalContentEventsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminExternalContentEventsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminExternalContentEventsQuery, AdminExternalContentEventsQueryVariables | undefined>({ query: AdminExternalContentEventsDocument, variables: undefined, ...options });
};
export const AdminGdprErasurePreviewDocument = gql`
    query AdminGdprErasurePreview($target: GdprErasureTarget!) {
  gdprErasurePreview(target: $target) {
    userId
    membersId
    personUuid
    name
    alreadyErasedAt
    counts {
      scoreEntries
      totalPoints
      achievements
      challengeRecords
      memberships
      progressRecords
      quizRecords
      consentRecords
      feedback
      pushRecords
      authSessions
      roles
      contentEvents
      pendingConsentEvents
      webhookLogs
    }
  }
}
    `;

export function useAdminGdprErasurePreviewQuery(options?: Omit<Urql.UseQueryArgs<never, AdminGdprErasurePreviewQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminGdprErasurePreviewQuery, AdminGdprErasurePreviewQueryVariables | undefined>({ query: AdminGdprErasurePreviewDocument, variables: undefined, ...options });
};
export const AdminGdprEraseUserDocument = gql`
    mutation AdminGdprEraseUser($input: GdprEraseUserInput!) {
  gdprEraseUser(input: $input) {
    erasureId
    userId
  }
}
    `;

export function useAdminGdprEraseUserMutation() {
  return Urql.useMutation<AdminGdprEraseUserMutation, AdminGdprEraseUserMutationVariables>(AdminGdprEraseUserDocument);
};
export const AdminProjectSwitcherDocument = gql`
    query AdminProjectSwitcher {
  projects(first: 100, filter: {archived: false}) {
    edges {
      node {
        id
        name
        startDate
        endDate
        branding {
          logoImage {
            url
          }
        }
      }
    }
  }
  currentProject {
    id
  }
}
    `;

export function useAdminProjectSwitcherQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectSwitcherQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectSwitcherQuery, AdminProjectSwitcherQueryVariables | undefined>({ query: AdminProjectSwitcherDocument, variables: undefined, ...options });
};
export const AdminUserPickerSearchDocument = gql`
    query AdminUserPickerSearch($query: String, $projectId: ID) {
  users(first: 20, filter: {query: $query, projectId: $projectId}) {
    edges {
      node {
        id
        name
        image {
          url
        }
        church {
          id
          name
        }
      }
    }
  }
}
    `;

export function useAdminUserPickerSearchQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUserPickerSearchQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUserPickerSearchQuery, AdminUserPickerSearchQueryVariables | undefined>({ query: AdminUserPickerSearchDocument, variables: undefined, ...options });
};
export const AdminUserPickerSelectedDocument = gql`
    query AdminUserPickerSelected($ids: [ID!]) {
  users(first: 1, filter: {ids: $ids}) {
    edges {
      node {
        id
        name
        image {
          url
        }
        church {
          id
          name
        }
      }
    }
  }
}
    `;

export function useAdminUserPickerSelectedQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUserPickerSelectedQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUserPickerSelectedQuery, AdminUserPickerSelectedQueryVariables | undefined>({ query: AdminUserPickerSelectedDocument, variables: undefined, ...options });
};
export const AdminLeaderboardConfigFormOptionsDocument = gql`
    query AdminLeaderboardConfigFormOptions($projectId: ID!) {
  project(id: $projectId) {
    id
  }
  teams(filter: {projectId: $projectId}, first: 500) {
    edges {
      node {
        id
        name
      }
    }
  }
  superteams(filter: {projectId: $projectId}, first: 500) {
    edges {
      node {
        id
        name
      }
    }
  }
  churches(first: 500) {
    edges {
      node {
        id
        name
      }
    }
  }
}
    `;

export function useAdminLeaderboardConfigFormOptionsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminLeaderboardConfigFormOptionsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminLeaderboardConfigFormOptionsQuery, AdminLeaderboardConfigFormOptionsQueryVariables | undefined>({ query: AdminLeaderboardConfigFormOptionsDocument, variables: undefined, ...options });
};
export const AdminLeaderboardPreviewDocument = gql`
    query AdminLeaderboardPreview($id: ID!) {
  leaderboardConfig(id: $id) {
    id
    name
    leaderboard {
      totalCount
      edges {
        node {
          ...LeaderboardEntryWithDescriptionFields
        }
      }
      me {
        ...LeaderboardEntryWithDescriptionFields
      }
      nearestChurchRivals {
        ...LeaderboardEntryWithDescriptionFields
      }
    }
  }
}
    ${LeaderboardEntryWithDescriptionFieldsFragmentDoc}`;

export function useAdminLeaderboardPreviewQuery(options?: Omit<Urql.UseQueryArgs<never, AdminLeaderboardPreviewQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminLeaderboardPreviewQuery, AdminLeaderboardPreviewQueryVariables | undefined>({ query: AdminLeaderboardPreviewDocument, variables: undefined, ...options });
};
export const AdminUsersToAddToProjectCountDocument = gql`
    query AdminUsersToAddToProjectCount($projectId: ID!, $target: AddUsersToProjectTargetInput!) {
  usersToAddToProjectCount(projectId: $projectId, target: $target)
}
    `;

export function useAdminUsersToAddToProjectCountQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUsersToAddToProjectCountQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUsersToAddToProjectCountQuery, AdminUsersToAddToProjectCountQueryVariables | undefined>({ query: AdminUsersToAddToProjectCountDocument, variables: undefined, ...options });
};
export const AddUsersToProjectDocument = gql`
    mutation AddUsersToProject($projectId: ID!, $target: AddUsersToProjectTargetInput!) {
  addUsersToProjectAsync(projectId: $projectId, target: $target) {
    id
    status
    totalCount
    successCount
    failureCount
    errorMessage
  }
}
    `;

export function useAddUsersToProjectMutation() {
  return Urql.useMutation<AddUsersToProjectMutation, AddUsersToProjectMutationVariables>(AddUsersToProjectDocument);
};
export const AdminProjectEngagementDocument = gql`
    query AdminProjectEngagement($projectId: ID!) {
  challenges(first: 50, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
        completionCount
      }
    }
  }
  achievements(first: 50, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
        awardedUserCount
        imageCompletedObject {
          ...ImageFields
        }
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminProjectEngagementQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectEngagementQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectEngagementQuery, AdminProjectEngagementQueryVariables | undefined>({ query: AdminProjectEngagementDocument, variables: undefined, ...options });
};
export const AdminProjectSectionCountsDocument = gql`
    query AdminProjectSectionCounts($projectId: ID!, $withTrend: Boolean!) {
  project(id: $projectId) {
    id
    activityTrend(days: 14) @include(if: $withTrend) {
      date
      points
      activeUsers
    }
  }
  challenges(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  achievements(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  achievementBadges: achievements(first: 50, filter: {projectId: $projectId}) @include(if: $withTrend) {
    edges {
      node {
        id
        name
        awardedUserCount
        imageCompletedObject {
          ...ImageFields
        }
      }
    }
  }
  events(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  superteams(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  teams(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  users(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminProjectSectionCountsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectSectionCountsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectSectionCountsQuery, AdminProjectSectionCountsQueryVariables | undefined>({ query: AdminProjectSectionCountsDocument, variables: undefined, ...options });
};
export const CreateScoreAdjustmentDocument = gql`
    mutation CreateScoreAdjustment($input: CreateScoreAdjustmentInput!) {
  createScoreAdjustment(input: $input) {
    id
    points
    reason
  }
}
    `;

export function useCreateScoreAdjustmentMutation() {
  return Urql.useMutation<CreateScoreAdjustmentMutation, CreateScoreAdjustmentMutationVariables>(CreateScoreAdjustmentDocument);
};
export const AdminSetUserConsentDocument = gql`
    mutation AdminSetUserConsent($userId: ID!, $consentId: ID!, $action: ConsentAction!) {
  adminSetUserConsent(userId: $userId, consentId: $consentId, action: $action) {
    id
    action
  }
}
    `;

export function useAdminSetUserConsentMutation() {
  return Urql.useMutation<AdminSetUserConsentMutation, AdminSetUserConsentMutationVariables>(AdminSetUserConsentDocument);
};
export const SyncUserDocument = gql`
    mutation SyncUser($userId: ID!) {
  syncUser(userId: $userId) {
    user {
      id
      name
      personUuid
      churchLockedUntil
      church {
        id
        name
      }
    }
    contentEventsProcessed
    churchUpdated
    churchLockSkipped
    personUuidUpdated
  }
}
    `;

export function useSyncUserMutation() {
  return Urql.useMutation<SyncUserMutation, SyncUserMutationVariables>(SyncUserDocument);
};
export const LockUserChurchDocument = gql`
    mutation LockUserChurch($userId: ID!) {
  lockUserChurch(userId: $userId) {
    id
    churchLockedUntil
    church {
      id
      name
    }
  }
}
    `;

export function useLockUserChurchMutation() {
  return Urql.useMutation<LockUserChurchMutation, LockUserChurchMutationVariables>(LockUserChurchDocument);
};
export const UnlockUserChurchDocument = gql`
    mutation UnlockUserChurch($userId: ID!) {
  unlockUserChurch(userId: $userId) {
    id
    churchLockedUntil
    church {
      id
      name
    }
  }
}
    `;

export function useUnlockUserChurchMutation() {
  return Urql.useMutation<UnlockUserChurchMutation, UnlockUserChurchMutationVariables>(UnlockUserChurchDocument);
};
export const AdminUserRoleScopeOptionsDocument = gql`
    query AdminUserRoleScopeOptions {
  churches(first: 500) {
    edges {
      node {
        id
        name
      }
    }
  }
  projects(first: 200, filter: {archived: false}) {
    edges {
      node {
        id
        name
      }
    }
  }
}
    `;

export function useAdminUserRoleScopeOptionsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUserRoleScopeOptionsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUserRoleScopeOptionsQuery, AdminUserRoleScopeOptionsQueryVariables | undefined>({ query: AdminUserRoleScopeOptionsDocument, variables: undefined, ...options });
};
export const AdminUserRoleTeamOptionsDocument = gql`
    query AdminUserRoleTeamOptions($projectId: ID!) {
  teams(first: 500, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
      }
    }
  }
}
    `;

export function useAdminUserRoleTeamOptionsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUserRoleTeamOptionsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUserRoleTeamOptionsQuery, AdminUserRoleTeamOptionsQueryVariables | undefined>({ query: AdminUserRoleTeamOptionsDocument, variables: undefined, ...options });
};
export const AdminProjectShellDocument = gql`
    query AdminProjectShell($projectId: ID!) {
  project(id: $projectId) {
    id
    name
    description
    startDate
    endDate
    archivedAt
    branding {
      logoImage {
        ...ImageFields
      }
      rounding
      colors {
        light {
          accent
        }
        dark {
          accent
        }
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminProjectShellQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectShellQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectShellQuery, AdminProjectShellQueryVariables | undefined>({ query: AdminProjectShellDocument, variables: undefined, ...options });
};
export const AdminChurchPageDocument = gql`
    query AdminChurchPage($id: ID!) {
  church(id: $id) {
    id
    name
    country
    category
  }
}
    `;

export function useAdminChurchPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminChurchPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminChurchPageQuery, AdminChurchPageQueryVariables | undefined>({ query: AdminChurchPageDocument, variables: undefined, ...options });
};
export const UpdateChurchDocument = gql`
    mutation UpdateChurch($id: ID!, $input: UpdateChurchInput!) {
  updateChurch(id: $id, input: $input) {
    id
    name
    country
    category
  }
}
    `;

export function useUpdateChurchMutation() {
  return Urql.useMutation<UpdateChurchMutation, UpdateChurchMutationVariables>(UpdateChurchDocument);
};
export const AdminConsentPageDocument = gql`
    query AdminConsentPage($id: ID!) {
  consent(id: $id) {
    id
    key
    version
    title
    shortText
    body {
      markdown
      html
    }
    url
    publishedAt
    archivedAt
    managementType
    managedBy
    isRequired
    project {
      id
      name
    }
    translationStatus {
      ...TranslationStatus
    }
  }
}
    ${TranslationStatusFragmentDoc}`;

export function useAdminConsentPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminConsentPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminConsentPageQuery, AdminConsentPageQueryVariables | undefined>({ query: AdminConsentPageDocument, variables: undefined, ...options });
};
export const AdminConsentsPageDocument = gql`
    query AdminConsentsPage($includeArchived: Boolean) {
  adminConsents(includeArchived: $includeArchived) {
    id
    key
    version
    title
    publishedAt
    archivedAt
    managementType
    isRequired
    project {
      id
      name
    }
  }
}
    `;

export function useAdminConsentsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminConsentsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminConsentsPageQuery, AdminConsentsPageQueryVariables | undefined>({ query: AdminConsentsPageDocument, variables: undefined, ...options });
};
export const AdminNewConsentProjectsDocument = gql`
    query AdminNewConsentProjects {
  projects(first: 100, filter: {archived: false}) {
    edges {
      node {
        id
        name
        startDate
        endDate
      }
    }
  }
}
    `;

export function useAdminNewConsentProjectsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminNewConsentProjectsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminNewConsentProjectsQuery, AdminNewConsentProjectsQueryVariables | undefined>({ query: AdminNewConsentProjectsDocument, variables: undefined, ...options });
};
export const AdminFeedbackPageDocument = gql`
    query AdminFeedbackPage($filter: FeedbackFilter, $first: Int, $after: String, $last: Int, $before: String) {
  feedback(
    filter: $filter
    first: $first
    after: $after
    last: $last
    before: $before
  ) {
    totalCount
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      cursor
      node {
        id
        message
        canContactMe
        userAgent
        platform
        screenWidth
        screenHeight
        appVersion
        locale
        projectId
        timezone
        contextUrl
        tags
        createdAt
        handledAt
        user {
          id
          name
        }
      }
    }
  }
}
    `;

export function useAdminFeedbackPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminFeedbackPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminFeedbackPageQuery, AdminFeedbackPageQueryVariables | undefined>({ query: AdminFeedbackPageDocument, variables: undefined, ...options });
};
export const AdminFeedbackFilteredUserDocument = gql`
    query AdminFeedbackFilteredUser($id: ID!) {
  user(id: $id) {
    id
    name
  }
}
    `;

export function useAdminFeedbackFilteredUserQuery(options?: Omit<Urql.UseQueryArgs<never, AdminFeedbackFilteredUserQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminFeedbackFilteredUserQuery, AdminFeedbackFilteredUserQueryVariables | undefined>({ query: AdminFeedbackFilteredUserDocument, variables: undefined, ...options });
};
export const FeedbackTagsDocument = gql`
    query FeedbackTags {
  feedbackTags
}
    `;

export function useFeedbackTagsQuery(options?: Omit<Urql.UseQueryArgs<never, FeedbackTagsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<FeedbackTagsQuery, FeedbackTagsQueryVariables | undefined>({ query: FeedbackTagsDocument, variables: undefined, ...options });
};
export const FeedbackPlatformsDocument = gql`
    query FeedbackPlatforms {
  feedbackPlatforms
}
    `;

export function useFeedbackPlatformsQuery(options?: Omit<Urql.UseQueryArgs<never, FeedbackPlatformsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<FeedbackPlatformsQuery, FeedbackPlatformsQueryVariables | undefined>({ query: FeedbackPlatformsDocument, variables: undefined, ...options });
};
export const UpdateFeedbackTagsDocument = gql`
    mutation UpdateFeedbackTags($feedbackId: ID!, $tags: [String!]!) {
  updateFeedbackTags(feedbackId: $feedbackId, tags: $tags) {
    id
    tags
  }
}
    `;

export function useUpdateFeedbackTagsMutation() {
  return Urql.useMutation<UpdateFeedbackTagsMutation, UpdateFeedbackTagsMutationVariables>(UpdateFeedbackTagsDocument);
};
export const AdminHomeProjectsDocument = gql`
    query AdminHomeProjects($now: DateTime!) {
  me {
    id
    name
  }
  projects(filter: {endDateAfter: $now, archived: false}, first: 100) {
    edges {
      node {
        id
        name
        description
        startDate
        endDate
        branding {
          logoImage {
            url
          }
        }
      }
    }
  }
}
    `;

export function useAdminHomeProjectsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminHomeProjectsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminHomeProjectsQuery, AdminHomeProjectsQueryVariables | undefined>({ query: AdminHomeProjectsDocument, variables: undefined, ...options });
};
export const AdminHomeFeedbackDocument = gql`
    query AdminHomeFeedback {
  feedback(first: 5, filter: {handled: false}) {
    totalCount
    edges {
      node {
        id
        message
        createdAt
        tags
        user {
          id
          name
        }
      }
    }
  }
}
    `;

export function useAdminHomeFeedbackQuery(options?: Omit<Urql.UseQueryArgs<never, AdminHomeFeedbackQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminHomeFeedbackQuery, AdminHomeFeedbackQueryVariables | undefined>({ query: AdminHomeFeedbackDocument, variables: undefined, ...options });
};
export const AdminBulkJobsPageDocument = gql`
    query AdminBulkJobsPage($filter: BulkJobFilter, $first: Int, $after: String, $last: Int, $before: String) {
  bulkJobs(
    filter: $filter
    first: $first
    after: $after
    last: $last
    before: $before
  ) {
    totalCount
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      cursor
      node {
        id
        operationType
        status
        totalCount
        processedCount
        successCount
        failureCount
        errorMessage
        createdAt
        startedAt
        completedAt
      }
    }
  }
}
    `;

export function useAdminBulkJobsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminBulkJobsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminBulkJobsPageQuery, AdminBulkJobsPageQueryVariables | undefined>({ query: AdminBulkJobsPageDocument, variables: undefined, ...options });
};
export const MaintenanceScoreJournalPreviewDocument = gql`
    query MaintenanceScoreJournalPreview($achievementId: ID!, $first: Int) {
  previewMissingScoreJournal(achievementId: $achievementId, first: $first) {
    totalUsers
    totalEvents
    affectedUsers {
      user {
        id
        name
      }
      eventCount
    }
  }
}
    `;

export function useMaintenanceScoreJournalPreviewQuery(options?: Omit<Urql.UseQueryArgs<never, MaintenanceScoreJournalPreviewQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<MaintenanceScoreJournalPreviewQuery, MaintenanceScoreJournalPreviewQueryVariables | undefined>({ query: MaintenanceScoreJournalPreviewDocument, variables: undefined, ...options });
};
export const MaintenanceContentProgressPreviewDocument = gql`
    query MaintenanceContentProgressPreview($first: Int) {
  previewMissingContentProgress(first: $first) {
    totalUsers
    totalEvents
    affectedUsers {
      user {
        id
        name
      }
      eventCount
    }
  }
}
    `;

export function useMaintenanceContentProgressPreviewQuery(options?: Omit<Urql.UseQueryArgs<never, MaintenanceContentProgressPreviewQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<MaintenanceContentProgressPreviewQuery, MaintenanceContentProgressPreviewQueryVariables | undefined>({ query: MaintenanceContentProgressPreviewDocument, variables: undefined, ...options });
};
export const FixMissingContentProgressAsyncDocument = gql`
    mutation FixMissingContentProgressAsync {
  fixMissingContentProgressAsync {
    id
    operationType
    status
    totalCount
    processedCount
    successCount
    failureCount
    errorMessage
  }
}
    `;

export function useFixMissingContentProgressAsyncMutation() {
  return Urql.useMutation<FixMissingContentProgressAsyncMutation, FixMissingContentProgressAsyncMutationVariables>(FixMissingContentProgressAsyncDocument);
};
export const BulkJobStatusDocument = gql`
    query BulkJobStatus($id: ID!) {
  bulkJob(id: $id) {
    id
    status
    totalCount
    processedCount
    successCount
    failureCount
    errorMessage
    completedAt
  }
}
    `;

export function useBulkJobStatusQuery(options?: Omit<Urql.UseQueryArgs<never, BulkJobStatusQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<BulkJobStatusQuery, BulkJobStatusQueryVariables | undefined>({ query: BulkJobStatusDocument, variables: undefined, ...options });
};
export const MaintenanceStreakProgressPreviewDocument = gql`
    query MaintenanceStreakProgressPreview {
  previewMissingStreakProgress {
    totalUsers
    totalEvents
    affectedUsers {
      user {
        id
        name
      }
      eventCount
    }
  }
}
    `;

export function useMaintenanceStreakProgressPreviewQuery(options?: Omit<Urql.UseQueryArgs<never, MaintenanceStreakProgressPreviewQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<MaintenanceStreakProgressPreviewQuery, MaintenanceStreakProgressPreviewQueryVariables | undefined>({ query: MaintenanceStreakProgressPreviewDocument, variables: undefined, ...options });
};
export const FixMissingStreakProgressAsyncDocument = gql`
    mutation FixMissingStreakProgressAsync {
  fixMissingStreakProgressAsync {
    id
    operationType
    status
    totalCount
    processedCount
    successCount
    failureCount
    errorMessage
  }
}
    `;

export function useFixMissingStreakProgressAsyncMutation() {
  return Urql.useMutation<FixMissingStreakProgressAsyncMutation, FixMissingStreakProgressAsyncMutationVariables>(FixMissingStreakProgressAsyncDocument);
};
export const ChurchAdminsPageDocument = gql`
    query ChurchAdminsPage($churchId: ID!) {
  usersWithRole(role: CHURCH_ADMIN, scopeType: CHURCH, scopeId: $churchId) {
    id
    name
    email
  }
  users(filter: {churchId: $churchId}, first: 500) {
    edges {
      node {
        id
        name
        email
      }
    }
  }
}
    `;

export function useChurchAdminsPageQuery(options?: Omit<Urql.UseQueryArgs<never, ChurchAdminsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ChurchAdminsPageQuery, ChurchAdminsPageQueryVariables | undefined>({ query: ChurchAdminsPageDocument, variables: undefined, ...options });
};
export const AdminKickOffPageDocument = gql`
    query AdminKickOffPage {
  frontendConfig
  myCurrentProject {
    myChurchTeams {
      members {
        id
        isTeamLead
      }
    }
  }
}
    `;

export function useAdminKickOffPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminKickOffPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminKickOffPageQuery, AdminKickOffPageQueryVariables | undefined>({ query: AdminKickOffPageDocument, variables: undefined, ...options });
};
export const ChurchAdminStatisticsPageDocument = gql`
    query ChurchAdminStatisticsPage {
  churchAdminStatistics {
    churchId
    churchName
    projectId
    projectName
    totalUsersInTeams
    lastUpdatedAt
    ageGroups {
      ageGroup
      userCount
      averageScore
    }
    userScores {
      userId
      totalScore
    }
  }
}
    `;

export function useChurchAdminStatisticsPageQuery(options?: Omit<Urql.UseQueryArgs<never, ChurchAdminStatisticsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ChurchAdminStatisticsPageQuery, ChurchAdminStatisticsPageQueryVariables | undefined>({ query: ChurchAdminStatisticsPageDocument, variables: undefined, ...options });
};
export const MyChurchUnitsPageDocument = gql`
    query MyChurchUnitsPage($filter: UserFilter) {
  users(filter: $filter, first: 1000) {
    edges {
      node {
        id
        name
        age
        gender
        teams {
          id
          name
        }
      }
    }
  }
  myCurrentProject {
    id
    name
    myChurchTeams {
      id
      name
      leaderboardExcluded
      averageAge
      joinCode
      members {
        id
        name
        isTeamLead
        user {
          id
          age
          gender
        }
      }
    }
  }
}
    `;

export function useMyChurchUnitsPageQuery(options?: Omit<Urql.UseQueryArgs<never, MyChurchUnitsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<MyChurchUnitsPageQuery, MyChurchUnitsPageQueryVariables | undefined>({ query: MyChurchUnitsPageDocument, variables: undefined, ...options });
};
export const AdminProjectAchievementPageDocument = gql`
    query AdminProjectAchievementPage($achievementId: ID!, $projectId: ID!) {
  participants: users(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  achievement(id: $achievementId) {
    __typename
    id
    name
    descriptionPending
    descriptionCompleted
    imagePendingObject {
      ...ImageFields
    }
    imageCompletedObject {
      ...ImageFields
    }
    notificationText
    awardedUserCount
    points
    hidden
    awardableFrom
    ... on ContentAchievement {
      items {
        id
        sortOrder
        externalContent {
          id
          planId
          taskId
          contentId
          contentType
          publishedAt
          source
          syncedAt
          createdAt
          updatedAt
          title
          translations {
            languageCode
            title
          }
        }
      }
    }
    ... on StreakAchievement {
      totalItems
      completedItemCount
      items {
        id
        sortOrder
        externalContent {
          id
          planId
          taskId
          contentType
          title
          source
          publishedAt
        }
      }
    }
    ... on QuizAchievement {
      quiz {
        id
        name
      }
      minScorePercentage
      requireCompletion
    }
    ... on QuizCountAchievement {
      quizzes {
        id
      }
      requiredCount
    }
    translationStatus {
      ...TranslationStatus
    }
    project {
      id
      name
      branding {
        colors {
          ...BrandingColorsFields
        }
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}
${TranslationStatusFragmentDoc}
${BrandingColorsFieldsFragmentDoc}`;

export function useAdminProjectAchievementPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectAchievementPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectAchievementPageQuery, AdminProjectAchievementPageQueryVariables | undefined>({ query: AdminProjectAchievementPageDocument, variables: undefined, ...options });
};
export const AdminProjectAchievementsDocument = gql`
    query AdminProjectAchievements($projectId: ID!) {
  participants: users(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  achievements(first: 50, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
        descriptionPending
        imageCompletedObject {
          ...ImageFields
        }
        points
        hidden
        awardedUserCount
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminProjectAchievementsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectAchievementsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectAchievementsQuery, AdminProjectAchievementsQueryVariables | undefined>({ query: AdminProjectAchievementsDocument, variables: undefined, ...options });
};
export const AdminProjectAchievementsNewPageDocument = gql`
    query AdminProjectAchievementsNewPage($projectId: ID!) {
  project(id: $projectId) {
    id
    name
    branding {
      colors {
        ...BrandingColorsFields
      }
    }
  }
}
    ${BrandingColorsFieldsFragmentDoc}`;

export function useAdminProjectAchievementsNewPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectAchievementsNewPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectAchievementsNewPageQuery, AdminProjectAchievementsNewPageQueryVariables | undefined>({ query: AdminProjectAchievementsNewPageDocument, variables: undefined, ...options });
};
export const AdminProjectChallengePageDocument = gql`
    query AdminProjectChallengePage($challengeId: ID!, $projectId: ID!) {
  participants: users(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  challenge(id: $challengeId) {
    __typename
    id
    name
    description
    image {
      url
    }
    buttonText
    notificationText
    publishedAt
    visibleAt
    startedAt
    endTime
    completionCount
    project {
      id
      name
      branding {
        colors {
          ...BrandingColorsFields
        }
      }
    }
    ... on SimpleChallenge {
      allowSelfCompletion
    }
    ... on ExternalChallenge {
      url
    }
    ... on PluginChallenge {
      pluginChallengeId
    }
    ... on QuizChallenge {
      quiz {
        id
        completionPoints
        randomizeQuestions
        revealCorrectAnswers
        timeoutSeconds
        questions {
          id
        }
      }
    }
    translationStatus {
      ...TranslationStatus
    }
  }
}
    ${BrandingColorsFieldsFragmentDoc}
${TranslationStatusFragmentDoc}`;

export function useAdminProjectChallengePageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectChallengePageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectChallengePageQuery, AdminProjectChallengePageQueryVariables | undefined>({ query: AdminProjectChallengePageDocument, variables: undefined, ...options });
};
export const AdminChallengeQuizPageDocument = gql`
    query AdminChallengeQuizPage($challengeId: ID!) {
  challenge(id: $challengeId) {
    __typename
    id
    name
    project {
      id
      name
      branding {
        colors {
          ...BrandingColorsFields
        }
      }
    }
    ... on QuizChallenge {
      quiz {
        id
        name
        description
        image {
          url
        }
        timeoutSeconds
        randomizeQuestions
        revealCorrectAnswers
        allowRetakes
        completionPoints
        questions {
          ...QuizQuestionFields
        }
      }
    }
  }
}
    ${BrandingColorsFieldsFragmentDoc}
${QuizQuestionFieldsFragmentDoc}`;

export function useAdminChallengeQuizPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminChallengeQuizPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminChallengeQuizPageQuery, AdminChallengeQuizPageQueryVariables | undefined>({ query: AdminChallengeQuizPageDocument, variables: undefined, ...options });
};
export const ReorderQuizQuestionsDocument = gql`
    mutation ReorderQuizQuestions($quizId: ID!, $questionIds: [ID!]!) {
  reorderQuizQuestions(quizId: $quizId, questionIds: $questionIds) {
    id
    questionOrder
  }
}
    `;

export function useReorderQuizQuestionsMutation() {
  return Urql.useMutation<ReorderQuizQuestionsMutation, ReorderQuizQuestionsMutationVariables>(ReorderQuizQuestionsDocument);
};
export const AdminChallengeResultsPageDocument = gql`
    query AdminChallengeResultsPage($challengeId: ID!) {
  challenge(id: $challengeId) {
    __typename
    id
    name
    project {
      id
      name
    }
    ... on QuizChallenge {
      quiz {
        id
        name
      }
    }
  }
}
    `;

export function useAdminChallengeResultsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminChallengeResultsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminChallengeResultsPageQuery, AdminChallengeResultsPageQueryVariables | undefined>({ query: AdminChallengeResultsPageDocument, variables: undefined, ...options });
};
export const AdminQuizResultsDocument = gql`
    query AdminQuizResults($quizId: ID!) {
  quizResults(quizId: $quizId) {
    submissionCount
    participantCount
    sessionCount
    averageScore
    averageMaxScore
    averageScorePercentage
    questions {
      __typename
      question {
        id
        questionText
        questionOrder
      }
      responseCount
      ... on PredefinedQuestionResults {
        correctCount
        options {
          answer {
            id
            answerText
          }
          count
          percentage
          isCorrect
        }
      }
      ... on NumberQuestionResults {
        average
        median
        min
        max
        buckets {
          from
          to
          count
          percentage
        }
      }
      ... on FreeTextQuestionResults {
        distinctCount
        groups {
          text
          count
          percentage
        }
        responses
      }
      ... on OrderingQuestionResults {
        fullyCorrectCount
        items {
          item {
            id
            itemText
          }
          correctPosition
          correctlyPlacedCount
          percentage
        }
      }
    }
  }
}
    `;

export function useAdminQuizResultsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminQuizResultsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminQuizResultsQuery, AdminQuizResultsQueryVariables | undefined>({ query: AdminQuizResultsDocument, variables: undefined, ...options });
};
export const AdminChallengeSessionsPageDocument = gql`
    query AdminChallengeSessionsPage($challengeId: ID!) {
  challenge(id: $challengeId) {
    __typename
    id
    name
    project {
      id
      name
    }
    ... on QuizChallenge {
      quiz {
        id
      }
    }
  }
}
    `;

export function useAdminChallengeSessionsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminChallengeSessionsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminChallengeSessionsPageQuery, AdminChallengeSessionsPageQueryVariables | undefined>({ query: AdminChallengeSessionsPageDocument, variables: undefined, ...options });
};
export const AdminProjectChallengesDocument = gql`
    query AdminProjectChallenges($projectId: ID!, $filter: ChallengeFilter, $first: Int, $after: String, $last: Int, $before: String) {
  participants: users(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  challenges(
    filter: $filter
    first: $first
    after: $after
    last: $last
    before: $before
  ) {
    totalCount
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      cursor
      node {
        __typename
        id
        name
        description
        completionCount
        image {
          ...ImageFields
        }
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminProjectChallengesQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectChallengesQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectChallengesQuery, AdminProjectChallengesQueryVariables | undefined>({ query: AdminProjectChallengesDocument, variables: undefined, ...options });
};
export const AdminProjectChallengeNewPageDocument = gql`
    query AdminProjectChallengeNewPage($projectId: ID!) {
  project(id: $projectId) {
    id
    name
    branding {
      colors {
        ...BrandingColorsFields
      }
    }
  }
}
    ${BrandingColorsFieldsFragmentDoc}`;

export function useAdminProjectChallengeNewPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectChallengeNewPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectChallengeNewPageQuery, AdminProjectChallengeNewPageQueryVariables | undefined>({ query: AdminProjectChallengeNewPageDocument, variables: undefined, ...options });
};
export const AdminProjectConsentsPageDocument = gql`
    query AdminProjectConsentsPage($projectId: ID!, $includeArchived: Boolean) {
  adminConsents(projectId: $projectId, includeArchived: $includeArchived) {
    id
    key
    version
    title
    publishedAt
    archivedAt
    managementType
    isRequired
    project {
      id
      name
    }
  }
}
    `;

export function useAdminProjectConsentsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectConsentsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectConsentsPageQuery, AdminProjectConsentsPageQueryVariables | undefined>({ query: AdminProjectConsentsPageDocument, variables: undefined, ...options });
};
export const AdminProjectEditPageDocument = gql`
    query AdminProjectEditPage($projectId: ID!) {
  project(id: $projectId) {
    id
    name
    description
    startDate
    endDate
    archivedAt
    branding {
      ...BrandingFields
    }
    rules {
      markdown
      html
    }
    infoMessage {
      markdown
      html
    }
    infoMessageStart
    infoMessageEnd
    translationStatus {
      ...TranslationStatus
    }
  }
}
    ${BrandingFieldsFragmentDoc}
${TranslationStatusFragmentDoc}`;

export function useAdminProjectEditPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectEditPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectEditPageQuery, AdminProjectEditPageQueryVariables | undefined>({ query: AdminProjectEditPageDocument, variables: undefined, ...options });
};
export const AdminProjectEventPageDocument = gql`
    query AdminProjectEventPage($eventId: ID!) {
  event(id: $eventId) {
    id
    name
    description
    startDate
    endDate
    translationStatus {
      ...TranslationStatus
    }
    parentProject {
      id
      name
    }
  }
}
    ${TranslationStatusFragmentDoc}`;

export function useAdminProjectEventPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectEventPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectEventPageQuery, AdminProjectEventPageQueryVariables | undefined>({ query: AdminProjectEventPageDocument, variables: undefined, ...options });
};
export const AdminProjectEventsDocument = gql`
    query AdminProjectEvents($projectId: ID!) {
  events(first: 50, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
        description
        startDate
        endDate
      }
    }
  }
}
    `;

export function useAdminProjectEventsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectEventsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectEventsQuery, AdminProjectEventsQueryVariables | undefined>({ query: AdminProjectEventsDocument, variables: undefined, ...options });
};
export const AdminProjectOverviewDocument = gql`
    query AdminProjectOverview($projectId: ID!, $withTrend: Boolean!) {
  project(id: $projectId) {
    id
    activityTrend(days: 14) @include(if: $withTrend) {
      date
      points
      activeUsers
    }
  }
  users(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  teams(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  challenges(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  achievements(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  events(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  superteams(first: 0, filter: {projectId: $projectId}) {
    totalCount
  }
  currentProject {
    id
  }
}
    `;

export function useAdminProjectOverviewQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectOverviewQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectOverviewQuery, AdminProjectOverviewQueryVariables | undefined>({ query: AdminProjectOverviewDocument, variables: undefined, ...options });
};
export const AdminSetCurrentProjectDocument = gql`
    mutation AdminSetCurrentProject($projectId: ID!) {
  setCurrentProject(projectId: $projectId) {
    id
    name
  }
}
    `;

export function useAdminSetCurrentProjectMutation() {
  return Urql.useMutation<AdminSetCurrentProjectMutation, AdminSetCurrentProjectMutationVariables>(AdminSetCurrentProjectDocument);
};
export const AdminProjectLeaderboardPageDocument = gql`
    query AdminProjectLeaderboardPage($id: ID!) {
  leaderboardConfig(id: $id) {
    ...LeaderboardConfigFields
    project {
      id
      branding {
        colors {
          ...BrandingColorsFields
        }
      }
    }
  }
}
    ${LeaderboardConfigFieldsFragmentDoc}
${BrandingColorsFieldsFragmentDoc}`;

export function useAdminProjectLeaderboardPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectLeaderboardPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectLeaderboardPageQuery, AdminProjectLeaderboardPageQueryVariables | undefined>({ query: AdminProjectLeaderboardPageDocument, variables: undefined, ...options });
};
export const AdminProjectLeaderboardsDocument = gql`
    query AdminProjectLeaderboards($projectId: ID!) {
  project(id: $projectId) {
    id
    leaderboards {
      ...LeaderboardConfigFields
    }
  }
}
    ${LeaderboardConfigFieldsFragmentDoc}`;

export function useAdminProjectLeaderboardsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectLeaderboardsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectLeaderboardsQuery, AdminProjectLeaderboardsQueryVariables | undefined>({ query: AdminProjectLeaderboardsDocument, variables: undefined, ...options });
};
export const AdminExternalLinksDocument = gql`
    query AdminExternalLinks($projectId: ID!) {
  project(id: $projectId) {
    id
    externalLinks {
      id
      title
      description
      url
      sortOrder
      image {
        ...ImageFields
      }
      translationStatus {
        ...TranslationStatus
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}
${TranslationStatusFragmentDoc}`;

export function useAdminExternalLinksQuery(options?: Omit<Urql.UseQueryArgs<never, AdminExternalLinksQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminExternalLinksQuery, AdminExternalLinksQueryVariables | undefined>({ query: AdminExternalLinksDocument, variables: undefined, ...options });
};
export const AdminScoresPageDocument = gql`
    query AdminScoresPage($filter: ScoreJournalFilter, $first: Int, $after: String, $last: Int, $before: String) {
  adminScoreJournal(
    filter: $filter
    first: $first
    after: $after
    last: $last
    before: $before
  ) {
    totalCount
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      cursor
      node {
        id
        points
        sourceType
        reason
        createdAt
        user {
          id
          name
        }
        project {
          id
          name
        }
        awardedBy {
          id
          name
        }
      }
    }
  }
}
    `;

export function useAdminScoresPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminScoresPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminScoresPageQuery, AdminScoresPageQueryVariables | undefined>({ query: AdminScoresPageDocument, variables: undefined, ...options });
};
export const AdminScoresFilteredUserDocument = gql`
    query AdminScoresFilteredUser($id: ID!) {
  user(id: $id) {
    id
    name
  }
}
    `;

export function useAdminScoresFilteredUserQuery(options?: Omit<Urql.UseQueryArgs<never, AdminScoresFilteredUserQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminScoresFilteredUserQuery, AdminScoresFilteredUserQueryVariables | undefined>({ query: AdminScoresFilteredUserDocument, variables: undefined, ...options });
};
export const DeleteScoreJournalEntryDocument = gql`
    mutation DeleteScoreJournalEntry($id: ID!) {
  deleteScoreJournalEntry(id: $id)
}
    `;

export function useDeleteScoreJournalEntryMutation() {
  return Urql.useMutation<DeleteScoreJournalEntryMutation, DeleteScoreJournalEntryMutationVariables>(DeleteScoreJournalEntryDocument);
};
export const AdminSuperTeamDetailPageDocument = gql`
    query AdminSuperTeamDetailPage($id: ID!, $projectId: ID!) {
  superteam(id: $id) {
    id
    name
    description
    color
    image {
      ...ImageFields
    }
    teams {
      id
      name
      description
    }
  }
  teams(first: 200, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
        superTeam {
          id
        }
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminSuperTeamDetailPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminSuperTeamDetailPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminSuperTeamDetailPageQuery, AdminSuperTeamDetailPageQueryVariables | undefined>({ query: AdminSuperTeamDetailPageDocument, variables: undefined, ...options });
};
export const AdminProjectSuperteamsDocument = gql`
    query AdminProjectSuperteams($projectId: ID!) {
  superteams(first: 50, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
        description
        color
        image {
          ...ImageFields
        }
        teams {
          id
        }
      }
    }
  }
}
    ${ImageFieldsFragmentDoc}`;

export function useAdminProjectSuperteamsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectSuperteamsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectSuperteamsQuery, AdminProjectSuperteamsQueryVariables | undefined>({ query: AdminProjectSuperteamsDocument, variables: undefined, ...options });
};
export const AdminTeamPageDocument = gql`
    query AdminTeamPage($id: ID!) {
  team(id: $id) {
    id
    name
    description
    joinCode
    leaderboardExcluded
    averageAge
    members {
      id
      name
      isTeamLead
      joinedAt
      user {
        id
        image {
          url
        }
      }
      church {
        id
        name
      }
    }
    superTeam {
      id
      name
    }
    memberLeaderboard {
      id
      score
      rank
    }
  }
}
    `;

export function useAdminTeamPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminTeamPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminTeamPageQuery, AdminTeamPageQueryVariables | undefined>({ query: AdminTeamPageDocument, variables: undefined, ...options });
};
export const AdminTeamsPageDocument = gql`
    query AdminTeamsPage($filter: TeamFilter, $first: Int, $after: String, $last: Int, $before: String) {
  teams(
    filter: $filter
    first: $first
    after: $after
    last: $last
    before: $before
  ) {
    totalCount
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      cursor
      node {
        id
        name
        description
        members {
          id
        }
        parentProject {
          id
          name
        }
        superTeam {
          id
          name
        }
      }
    }
  }
}
    `;

export function useAdminTeamsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminTeamsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminTeamsPageQuery, AdminTeamsPageQueryVariables | undefined>({ query: AdminTeamsPageDocument, variables: undefined, ...options });
};
export const AdminTeamsPageSuperTeamsDocument = gql`
    query AdminTeamsPageSuperTeams($projectId: ID!) {
  superteams(first: 100, filter: {projectId: $projectId}) {
    edges {
      node {
        id
        name
      }
    }
  }
}
    `;

export function useAdminTeamsPageSuperTeamsQuery(options?: Omit<Urql.UseQueryArgs<never, AdminTeamsPageSuperTeamsQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminTeamsPageSuperTeamsQuery, AdminTeamsPageSuperTeamsQueryVariables | undefined>({ query: AdminTeamsPageSuperTeamsDocument, variables: undefined, ...options });
};
export const AdminProjectsPageDocument = gql`
    query AdminProjectsPage {
  projects(first: 100, filter: {archived: false}) {
    edges {
      node {
        id
        name
        description
        endDate
        startDate
        branding {
          logoImage {
            url
          }
        }
      }
    }
  }
  currentProject {
    id
  }
}
    `;

export function useAdminProjectsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminProjectsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminProjectsPageQuery, AdminProjectsPageQueryVariables | undefined>({ query: AdminProjectsPageDocument, variables: undefined, ...options });
};
export const AdminSettingsPageDocument = gql`
    query AdminSettingsPage {
  settings {
    key
    value
    valueType
    description
    requiresRestart
    envVar
    editable
  }
  currentProject {
    id
    name
  }
  projects(first: 100, filter: {archived: false}) {
    edges {
      node {
        id
        name
        startDate
        endDate
      }
    }
  }
}
    `;

export function useAdminSettingsPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminSettingsPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminSettingsPageQuery, AdminSettingsPageQueryVariables | undefined>({ query: AdminSettingsPageDocument, variables: undefined, ...options });
};
export const SetCurrentProjectDocument = gql`
    mutation SetCurrentProject($projectId: ID!) {
  setCurrentProject(projectId: $projectId) {
    id
    name
  }
}
    `;

export function useSetCurrentProjectMutation() {
  return Urql.useMutation<SetCurrentProjectMutation, SetCurrentProjectMutationVariables>(SetCurrentProjectDocument);
};
export const SetSettingsDocument = gql`
    mutation SetSettings($input: [SettingInput!]!) {
  setSettings(input: $input) {
    key
    value
  }
}
    `;

export function useSetSettingsMutation() {
  return Urql.useMutation<SetSettingsMutation, SetSettingsMutationVariables>(SetSettingsDocument);
};
export const LegacyTeamRedirectDocument = gql`
    query LegacyTeamRedirect($id: ID!) {
  team(id: $id) {
    id
    parentProject {
      id
    }
  }
}
    `;

export function useLegacyTeamRedirectQuery(options?: Omit<Urql.UseQueryArgs<never, LegacyTeamRedirectQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<LegacyTeamRedirectQuery, LegacyTeamRedirectQueryVariables | undefined>({ query: LegacyTeamRedirectDocument, variables: undefined, ...options });
};
export const AdminAchievementsForPickerDocument = gql`
    query AdminAchievementsForPicker($projectId: ID!) {
  achievements(first: 200, filter: {projectId: $projectId}) {
    edges {
      node {
        __typename
        id
        name
      }
    }
  }
}
    `;

export function useAdminAchievementsForPickerQuery(options?: Omit<Urql.UseQueryArgs<never, AdminAchievementsForPickerQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminAchievementsForPickerQuery, AdminAchievementsForPickerQueryVariables | undefined>({ query: AdminAchievementsForPickerDocument, variables: undefined, ...options });
};
export const AdminCheckAchievementProgressDocument = gql`
    query AdminCheckAchievementProgress($userId: ID!, $achievementId: ID!) {
  adminCheckAchievementProgress(userId: $userId, achievementId: $achievementId) {
    achievement {
      __typename
      ... on ContentAchievement {
        id
        name
        points
      }
      ... on StreakAchievement {
        id
        name
        points
      }
    }
    alreadyAwarded
    awardedAt
    items {
      contentItem {
        id
        sortOrder
        externalContent {
          id
          title
          taskId
          contentType
        }
      }
      completed
      completedAt
      completeBy
      completedWithinDeadline
    }
    completedCount
    totalCount
  }
}
    `;

export function useAdminCheckAchievementProgressQuery(options?: Omit<Urql.UseQueryArgs<never, AdminCheckAchievementProgressQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminCheckAchievementProgressQuery, AdminCheckAchievementProgressQueryVariables | undefined>({ query: AdminCheckAchievementProgressDocument, variables: undefined, ...options });
};
export const AdminAwardAchievementDocument = gql`
    mutation AdminAwardAchievement($userId: ID!, $achievementId: ID!) {
  awardAchievement(userId: $userId, achievementId: $achievementId) {
    id
    name
  }
}
    `;

export function useAdminAwardAchievementMutation() {
  return Urql.useMutation<AdminAwardAchievementMutation, AdminAwardAchievementMutationVariables>(AdminAwardAchievementDocument);
};
export const AdminUserPageCurrentProjectDocument = gql`
    query AdminUserPageCurrentProject {
  currentProject {
    id
  }
}
    `;

export function useAdminUserPageCurrentProjectQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUserPageCurrentProjectQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUserPageCurrentProjectQuery, AdminUserPageCurrentProjectQueryVariables | undefined>({ query: AdminUserPageCurrentProjectDocument, variables: undefined, ...options });
};
export const AdminUserPageDocument = gql`
    query AdminUserPage($id: ID!, $projectId: ID!) {
  user(id: $id) {
    id
    personUuid
    createdAt
    scrubbedAt
    name
    email
    membersId
    age
    image {
      url
    }
    language
    churchLockedUntil
    points(projectId: $projectId)
    pointsByProject {
      projectId
      projectName
      points
    }
    church {
      id
      name
    }
    teams {
      id
      name
      parentProject {
        id
        name
      }
    }
    roles {
      id
      role
      scope {
        id
        type
        church {
          id
          name
        }
        project {
          id
          name
        }
        team {
          id
          name
        }
      }
    }
    consentStatus {
      acceptedConsents {
        id
        action
        actionDate
        consent {
          id
          key
          title
          version
          managementType
        }
      }
      rejectedConsents {
        id
        action
        actionDate
        consent {
          id
          key
          title
          version
        }
      }
      pendingConsents {
        id
        key
        title
        version
      }
    }
  }
  adminScoreJournal(filter: {userId: $id}, last: 5) {
    totalCount
    edges {
      node {
        id
        points
        sourceType
        reason
        createdAt
        project {
          id
          name
        }
        awardedBy {
          id
          name
        }
      }
    }
  }
  feedback(filter: {userId: $id}, first: 10) {
    totalCount
    edges {
      node {
        id
        message
        canContactMe
        userAgent
        platform
        screenWidth
        screenHeight
        appVersion
        createdAt
      }
    }
  }
}
    `;

export function useAdminUserPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUserPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUserPageQuery, AdminUserPageQueryVariables | undefined>({ query: AdminUserPageDocument, variables: undefined, ...options });
};
export const AdminUsersPageDocument = gql`
    query AdminUsersPage($filter: UserFilter, $first: Int, $after: String, $last: Int, $before: String) {
  users(
    filter: $filter
    first: $first
    after: $after
    last: $last
    before: $before
  ) {
    totalCount
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      cursor
      node {
        id
        name
        email
        image {
          url
        }
        church {
          id
          name
        }
        roles {
          id
          role
        }
      }
    }
  }
}
    `;

export function useAdminUsersPageQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUsersPageQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUsersPageQuery, AdminUsersPageQueryVariables | undefined>({ query: AdminUsersPageDocument, variables: undefined, ...options });
};
export const AdminUsersPageChurchesDocument = gql`
    query AdminUsersPageChurches {
  churches(first: 500) {
    edges {
      node {
        id
        name
      }
    }
  }
}
    `;

export function useAdminUsersPageChurchesQuery(options?: Omit<Urql.UseQueryArgs<never, AdminUsersPageChurchesQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<AdminUsersPageChurchesQuery, AdminUsersPageChurchesQueryVariables | undefined>({ query: AdminUsersPageChurchesDocument, variables: undefined, ...options });
};
export const PointHistoryDocument = gql`
    query PointHistory($last: Int) {
  myCurrentProject {
    journal(last: $last) {
      edges {
        node {
          id
          sourceType
          reason
          source {
            __typename
            ... on Achievement {
              id
              name
            }
            ... on Challenge {
              id
              name
            }
            ... on Event {
              id
              name
            }
            ... on SimpleAchievement {
              id
              name
            }
            ... on ContentAchievement {
              id
              name
            }
            ... on StreakAchievement {
              id
              name
            }
          }
          points
          createdAt
        }
      }
    }
  }
}
    `;

export function usePointHistoryQuery(options?: Omit<Urql.UseQueryArgs<never, PointHistoryQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<PointHistoryQuery, PointHistoryQueryVariables | undefined>({ query: PointHistoryDocument, variables: undefined, ...options });
};
export const ProjectRulesDocument = gql`
    query ProjectRules {
  myCurrentProject {
    rules {
      markdown
      html
    }
  }
}
    `;

export function useProjectRulesQuery(options?: Omit<Urql.UseQueryArgs<never, ProjectRulesQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<ProjectRulesQuery, ProjectRulesQueryVariables | undefined>({ query: ProjectRulesDocument, variables: undefined, ...options });
};
export const CurrentProjectDocument = gql`
    query CurrentProject {
  myCurrentProject {
    id
    branding {
      ...BrandingFields
    }
    activeChallengesCount
    leaderboards {
      id
    }
  }
}
    ${BrandingFieldsFragmentDoc}`;

export function useCurrentProjectQuery(options?: Omit<Urql.UseQueryArgs<never, CurrentProjectQueryVariables | undefined>, 'query'>) {
  return Urql.useQuery<CurrentProjectQuery, CurrentProjectQueryVariables | undefined>({ query: CurrentProjectDocument, variables: undefined, ...options });
};