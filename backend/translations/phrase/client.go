package phrase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bcc-media/wayfarer/common"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/translations"
	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
)

var exportLanguageMap = map[string]string{
	"en": "en_us",
	"no": "nb",
}

var importLanguageMap = map[string]string{
	"en_us": "en",
	"nb":    "no",
}

func langForExport(lang string) string {
	if l, ok := exportLanguageMap[lang]; ok {
		return l
	}
	return lang
}

func langForImport(lang string) string {
	// Normalize to lowercase for consistent matching
	normalizedLang := strings.ToLower(lang)
	if l, ok := importLanguageMap[normalizedLang]; ok {
		return l
	}
	return normalizedLang
}

// Client for Phrase TMS based on https://cloud.memsource.com/web/docs/api
type Client struct {
	Config
	token           string
	targetLanguages []string
	tokenExpiry     time.Time
	httpClient      *resty.Client
	queries         *sqlc.Queries
}

// NewClient creates a new Phrase client with configurable target languages
func NewClient(queries *sqlc.Queries, config Config, languages []string) *Client {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://cloud.memsource.com/web/api2"
	}

	baseURL = strings.TrimSuffix(baseURL, "/")

	r := resty.New()
	r.BaseURL = baseURL

	return &Client{
		Config:          config,
		httpClient:      r,
		queries:         queries,
		targetLanguages: languages,
	}
}

// SetDebug sets the debug flag which will print details about,
// and the full request and response
func (c *Client) SetDebug(debug bool) {
	c.httpClient.SetDebug(debug)
}

type translationFile map[string]json.RawMessage

// SourceChangedNotificationID is the notification ID for the source changed notification in Phrase
const SourceChangedNotificationID string = "HwiJ0yOI4knHriGQ531nP5"

// SendToTranslation sends the data provided to Phrase
func (m *Client) SendToTranslation(ctx context.Context, collection string, data []common.TranslationData) error {
	err := m.Authenticate()
	if err != nil {
		return err
	}

	// Generate the final data structure
	outputFile := translationFile{}
	for _, d := range data {
		outputFile[d.ID] = d.Value
	}

	outputData, err := json.MarshalIndent(outputFile, "", "    ")
	if err != nil {
		slog.Error("Unable to marshal output data", "error", err)
		return err
	}

	filename := fmt.Sprintf("%s.json", collection)

	jobs, err := m.GetJobs(filename)
	if err != nil {
		slog.Error("Unable to get jobs", "filename", filename, "error", err)
		return err
	}

	existingJobs := []Job{}
	existingLangs := []string{}
	for _, job := range jobs {
		existingJobs = append(existingJobs, job)
		existingLangs = append(existingLangs, langForImport(job.TargetLang))
	}

	errList := []error{}
	if len(existingJobs) > 0 {
		err = m.UpdateSource(existingJobs, filename, outputData)
		if err != nil {
			slog.Error("Failed to update jobs in Phrase", "error", err)
			errList = append(errList, err)
		}
	}

	nonExisting, _ := lo.Difference(m.targetLanguages, existingLangs)
	if len(nonExisting) > 0 {
		nonExisting = lo.Map(nonExisting, func(s string, _ int) string { return langForExport(s) })
		err = m.CreateJob(nonExisting, "/", filename, outputData)
		if err != nil {
			slog.Error("Failed to create jobs in Phrase", "error", err)
			errList = append(errList, err)
		}
	}

	// Notify assigned users for all jobs at the end
	if len(jobs) > 0 {
		// Find the first step jobs
		firstStepJobs := lo.Filter(jobs, func(j Job, _ int) bool { return j.WorkflowLevel == 0 && j.Status != "new" })
		firstStepJobIDs := lo.Map(firstStepJobs, func(j Job, _ int) string { return j.UID })
		err = m.NotifyAssignedJobs(m.ProjectUID, firstStepJobIDs, SourceChangedNotificationID, nil, nil)
		if err != nil {
			slog.Error("Failed to notify assigned users after translation submission", "error", err)
			errList = append(errList, err)
		}
	}

	if len(errList) > 0 {
		return fmt.Errorf("phrase: sending %s failed: %w", filename, errors.Join(errList...))
	}
	return nil
}

func (c *Client) ProcessWebhook(ctx context.Context, originalRequest *http.Request, hookData []byte) (*translations.TranslatableCollection, []common.TranslationData, error) {
	payload := &WebhookPost{}
	err := json.Unmarshal(hookData, payload)
	if err != nil {
		slog.Error("Unable to unmarshal webhook data", "error", err, "data", string(hookData))
		return nil, nil, err
	}

	projectToCheck := payload.Metadata.Project.UID

	if payload.AsyncRequest != nil {
		projectToCheck = payload.AsyncRequest.Project.UID
	}

	if projectToCheck != c.ProjectUID {
		slog.Debug("Ignoring webhook", "projectToCheck", projectToCheck, "c.ProjectUID", c.ProjectUID)
		return nil, nil, nil
	}

	outData := []common.TranslationData{}

	if payload.AsyncRequest != nil {
		data := map[string]json.RawMessage{}

		asyncRequestID := fmt.Sprintf("%d", payload.AsyncRequest.ID)

		fileData, err := c.DownloadFile(ctx, payload.JobParts[0].UID, asyncRequestID)
		if err != nil {
			return nil, nil, err
		}

		err = json.Unmarshal(fileData, &data)

		collection := translations.TranslatableCollections.Parse(strings.TrimSuffix(payload.JobParts[0].FileName, ".json"))

		if err != nil {
			slog.Error("Unable to unmarshal json", "error", err, "filename", payload.JobParts[0].FileName, "data", string(fileData))
			return collection, nil, err
		}

		slog.Debug("Unmarshalled json", "filename", payload.JobParts[0].FileName)

		for k, v := range data {
			outData = append(outData, common.TranslationData{
				ID:       k,
				Value:    v,
				Language: langForImport(payload.JobParts[0].TargetLang),
			})
		}

		slog.Debug("Prepared translations to insert", "collection", collection.Value, "count", len(outData))

		return collection, outData, nil
	}

	for _, part := range payload.JobParts {
		if !part.Status.IsCompleted() {
			continue
		}

		if part.WorkflowLevel != 3 {
			slog.Debug("Skipping file", "filename", part.FileName, "workflowLevel", part.WorkflowLevel)
			continue
		}

		collection := translations.TranslatableCollections.Parse(strings.TrimSuffix(part.FileName, ".json"))
		if collection == nil {
			// Unknown collection
			slog.Warn("Unknown collection", "filename", part.FileName)
			continue
		}

		err := c.GetFileAsync(ctx, part.UID)
		if err != nil {
			return collection, nil, err
		}
		return collection, nil, nil

	}

	return nil, nil, nil
}

func (c *Client) Authenticate() error {
	if c.token != "" && c.tokenExpiry.After(time.Now()) {
		return nil
	}

	req := c.httpClient.R()
	req.SetBody(loginRequest{UserName: c.Username, Password: c.Password, UserUID: c.UserUID, Remember: true}).
		SetResult(&LoginResponse{})

	res, err := req.Post("v3/auth/login")

	if err != nil {
		return err
	}

	if res.StatusCode() != 200 {
		return fmt.Errorf("unexpected status code when authenticating to Phrase: %d", res.StatusCode())
	}

	respData := res.Result().(*LoginResponse)

	c.token = respData.Token

	expiry, err := time.Parse(phraseTimeFormat, respData.Expires)
	if err != nil {
		return err
	}

	c.tokenExpiry = expiry

	c.httpClient.SetAuthScheme("ApiToken")
	c.httpClient.SetAuthToken(c.token)

	return nil
}

func (c *Client) GetProject(projectID string) (*Project, error) {
	err := c.Authenticate()
	if err != nil {
		return nil, err
	}

	req := c.httpClient.R()

	req.SetPathParam("projectID", projectID)
	req.SetResult(&Project{})

	res, err := req.Get("v1/projects/{projectID}")
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != 200 {
		slog.Error("Unexpected status code when fetching project", "body", string(res.Body()), "projectID", projectID, "status", res.StatusCode())
		return nil, fmt.Errorf("unable to fetch project")
	}

	return res.Result().(*Project), nil
}

func (c *Client) updateJobsStatus(jobs []JobOnlyUID, status Status) error {
	err := c.Authenticate()
	if err != nil {
		return err
	}

	req := c.httpClient.R()

	req.SetBody(gin.H{"status": status, "jobs": jobs})

	res, err := req.Patch("v3/jobs")

	if err != nil {
		return err
	}

	if res.StatusCode() != 200 {
		body, _ := json.Marshal(res.Request.Body)
		slog.Error("Unexpected status code when updating jobs", "projectID", c.ProjectUID, "status", res.StatusCode(), "body", string(res.Body()), "req_body", string(body))
		return fmt.Errorf("unable to update jobs")
	}

	return nil
}

func (c *Client) CreateJob(targetLanguages []string, path, filename string, data []byte) error {
	err := c.Authenticate()
	if err != nil {
		return err
	}

	meta := CreateJobHeader{
		TargetLangs: targetLanguages,
		Path:        path,
	}

	metaJson, err := json.Marshal(meta)
	if err != nil {
		return err
	}

	res, err := c.httpClient.R().
		SetHeader("Memsource", string(metaJson)). // Yeah.... Don't ask
		SetHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename)).
		SetHeader("Content-Type", "application/octet-stream").
		SetBody(data).
		Post(fmt.Sprintf("v1/projects/%s/jobs", url.PathEscape(c.ProjectUID)))

	if err != nil {
		return err
	}

	if res.StatusCode() != 201 {
		slog.Error("Unexpected status code when creating job", "projectID", c.ProjectUID, "filename", string(res.Body()), "status", res.StatusCode())
		return fmt.Errorf("unable to fetch project")
	}

	return nil

}

func (c *Client) UpdateSource(jobs []Job, filename string, data []byte) error {
	err := c.Authenticate()
	if err != nil {
		return err
	}

	jobUIDs := lo.Map(jobs, func(j Job, _ int) JobOnlyUID { return JobOnlyUID{UID: j.UID} })

	err = c.updateJobsStatus(jobUIDs, StatusNew)
	if err != nil {
		return err
	}

	meta := UpdateSourceRequest{
		Jobs:                       jobUIDs,
		PreTranslate:               false,
		AllowAutomaticPostAnalysis: false,
	}

	metaJson, err := json.Marshal(meta)
	if err != nil {
		return err
	}

	res, err := c.httpClient.R().
		SetHeader("Memsource", string(metaJson)).
		SetHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename)).
		SetHeader("Content-Type", "application/octet-stream").
		SetBody(data).
		SetPathParam("projectUid", c.ProjectUID).
		Post("v1/projects/{projectUid}/jobs/source")

	if err != nil {
		return err
	}

	if res.StatusCode() != 200 {
		slog.Error("Unexpected status code when updating source", "projectID", c.ProjectUID, "filename", filename, "status", res.StatusCode(), "body", string(res.Body()), "url", res.Request.URL, "memsource-header", res.Request.Header.Get("Memsource"), "content-disposition-header", res.Request.Header.Get("Content-Disposition"))
		return fmt.Errorf("unexpected status code when updating source: %d, (%s)", res.StatusCode(), string(res.Body()))
	}

	return nil
}

func (c *Client) GetJob(jobUID string) (*Job, error) {
	err := c.Authenticate()
	if err != nil {
		return nil, err
	}

	req := c.httpClient.R()

	req.SetPathParam("projectID", c.ProjectUID)
	req.SetPathParam("jobUID", jobUID)

	req.SetResult(&Job{})

	res, err := req.Get("v1/projects/{projectID}/jobs/{jobUID}")
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != 200 {
		slog.Error("Unexpected status code when fetching job", "jobUID", jobUID, "status", res.StatusCode())
		return nil, err
	}

	return res.Result().(*Job), nil
}

func (c *Client) GetJobs(filename string) ([]Job, error) {
	err := c.Authenticate()
	if err != nil {
		return nil, err
	}

	var allJobs []Job
	pageNumber := 0

	for {
		req := c.httpClient.R()
		req.SetPathParam("projectID", c.ProjectUID)

		if filename != "" {
			req.SetQueryParam("filename", filename)
		}
		req.SetQueryParam("pageNumber", fmt.Sprintf("%d", pageNumber))

		req.SetResult(&JobsList{})

		res, err := req.Get("v1/projects/{projectID}/jobs")
		if err != nil {
			return nil, err
		}

		if res.StatusCode() != 200 {
			slog.Error("Unexpected status code when fetching jobs", "projectID", c.ProjectUID, "body", string(res.Body()), "status", res.StatusCode())
			return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode())
		}

		result := res.Result().(*JobsList)
		allJobs = append(allJobs, result.Content...)

		// Check if we've fetched all pages
		if pageNumber >= result.TotalPages-1 || len(result.Content) == 0 {
			break
		}
		pageNumber++
	}

	return allJobs, nil
}

func (c *Client) GetFileAsync(ctx context.Context, jobUID string) error {
	err := c.Authenticate()
	if err != nil {
		return err
	}

	req := c.httpClient.R()

	req.SetPathParam("projectUid", c.ProjectUID)
	req.SetPathParam("jobUid", jobUID)
	req.SetBody(gin.H{"callbackUrl": c.CallbackURL})
	req.SetResult(&AsyncRequestResponse{})

	res, err := req.Put("v3/projects/{projectUid}/jobs/{jobUid}/targetFile")
	if err != nil {
		return err
	}

	if res.StatusCode() != 202 {
		slog.Error("Unexpected status code when requesting result file", "jobUID", jobUID, "status", res.StatusCode(), "body", string(res.Body()))
		return err
	}

	slog.Debug("Requested result file", "jobUID", jobUID, "body", string(res.Body()))

	responseData := req.Result.(*AsyncRequestResponse)

	requestID := responseData.AsyncRequest.ID
	webhookID := responseData.AsyncRequest.Parent.ID

	// Store async job mapping in PostgreSQL instead of Redis
	err = c.queries.CreatePhraseAsyncJob(ctx, sqlc.CreatePhraseAsyncJobParams{
		AsyncRequestID: webhookID,
		JobUid:         requestID,
	})

	if err != nil {
		slog.Debug("Unable to create phrase async job record", "error", err)
	}

	return err
}

func (c *Client) DownloadFile(ctx context.Context, jobUID string, asyncRequestID string) ([]byte, error) {
	err := c.Authenticate()
	if err != nil {
		return nil, err
	}

	// Retrieve async job mapping from PostgreSQL instead of Redis
	downloadID, err := c.queries.GetPhraseAsyncJob(ctx, asyncRequestID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("async job not found for request ID: %s", asyncRequestID)
		}
		return nil, err
	}

	req := c.httpClient.R()
	req.SetPathParam("projectUid", c.ProjectUID)
	req.SetPathParam("jobUid", jobUID)
	req.SetPathParam("asyncRequestId", downloadID)
	req.SetBody(struct{}{})
	res, err := req.Get("v2/projects/{projectUid}/jobs/{jobUid}/downloadTargetFile/{asyncRequestId}")

	if err != nil {
		return nil, err
	}

	if res.StatusCode() != 200 {
		slog.Error("Unexpected status code when fetching file", "body", string(res.Body()), "jobUID", jobUID, "status", res.StatusCode())
		return nil, fmt.Errorf("unable to fetch file, status code: %d", res.StatusCode())
	}

	// Clean up the async job record after successful download
	_ = c.queries.DeletePhraseAsyncJob(ctx, asyncRequestID)

	return res.Body(), nil
}

// NotifyAssignedJobs notifies assigned users for jobs in a project
func (c *Client) NotifyAssignedJobs(projectUID string, jobUIDs []string, emailTemplateID string, cc, bcc []string) error {
	err := c.Authenticate()
	if err != nil {
		return err
	}

	if len(jobUIDs) == 0 {
		return nil
	}

	jobs := lo.Map(jobUIDs, func(uid string, _ int) JobOnlyUID { return JobOnlyUID{UID: uid} })
	var emailTemplate *struct {
		ID string `json:"id"`
	}

	if emailTemplateID != "" {
		emailTemplate = &struct {
			ID string `json:"id"`
		}{ID: emailTemplateID}
	}

	body := NotifyAssignedJobsRequest{
		Jobs:          jobs,
		EmailTemplate: emailTemplate,
		CC:            cc,
		BCC:           bcc,
	}

	req := c.httpClient.R()
	req.SetPathParam("projectUid", projectUID)
	req.SetHeader("Content-Type", "application/json")
	req.SetBody(body)

	resp, err := req.Post("v1/projects/{projectUid}/jobs/notifyAssigned")
	if err != nil {
		slog.Error("Failed to call notifyAssigned", "projectUID", projectUID, "error", err)
		return err
	}
	if resp.StatusCode() >= 300 {
		slog.Error("Phrase notifyAssigned failed", "projectUID", projectUID, "status", resp.StatusCode(), "body", resp.String())
		return fmt.Errorf("phrase notifyAssigned failed: %s", resp.String())
	}
	return nil
}
