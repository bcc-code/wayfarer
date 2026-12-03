// Command eztranslate-setup checks the EZTranslate integration and registers its webhook.
//
// It is idempotent: run it after creating the integration, and again whenever the
// project or callback URL changes.
//
//  1. Gets a token and prints the granted scopes.
//  2. Finds the project (EZTRANSLATE_PROJECT_ID, or by EZTRANSLATE_PROJECT_NAME) and checks upload access.
//     The EZTranslate API cannot create projects yet (POST /projects is planned), so a missing
//     project ends the command with instructions to create it in the app.
//  3. Makes sure a job.completed webhook for EZTRANSLATE_CALLBACK_URL exists for the project,
//     creating it if needed, and stores its signing secret in the settings table
//     (key eztranslate_webhook_secret). If the webhook exists but no secret is stored, the
//     secret is rotated so a fresh one can be stored. Then it sends a test event.
package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/bcc-media/wayfarer/internal/config"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/translations/eztranslate"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	ez := cfg.EZTranslate
	if ez.ClientID == "" || ez.ClientSecret == "" {
		return fmt.Errorf("EZTRANSLATE_CLIENT_ID and EZTRANSLATE_CLIENT_SECRET must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	client := eztranslate.NewClient(eztranslate.Config{
		BaseURL:      ez.BaseURL,
		TokenURL:     ez.TokenURL,
		ClientID:     ez.ClientID,
		ClientSecret: ez.ClientSecret,
		Debug:        ez.Debug,
	})

	// 1. Token
	scopes, err := client.GrantedScopes(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("✓ Authenticated. Scopes: %s\n", scopes)

	// 2. Project
	project, err := findProject(ctx, client, ez.ProjectID, ez.ProjectName)
	if err != nil {
		return err
	}
	if project == nil {
		return fmt.Errorf(`project %q was not found (or this integration has no access to it).

The EZTranslate API cannot create projects yet, so create it in the EZTranslate app:
  1. Create project %q with source language "no" and target languages: %s
  2. In the project's settings → Integrations, add this integration with "Read and upload" access
  3. Rerun this command`, ez.ProjectName, ez.ProjectName, strings.Join(ez.Languages, ", "))
	}

	access := "none"
	if project.IntegrationAccess != nil {
		access = *project.IntegrationAccess
	}
	fmt.Printf("✓ Project %q: %s (access: %s, source: %s, targets: %s)\n",
		project.Name, project.ID, access, project.SourceLang, strings.Join(project.TargetLangs, ","))
	if !project.CanUpload() {
		fmt.Println("! The integration cannot upload to this project. Set its access to \"Read and upload\" in the project's Integrations settings.")
	}
	if missing := missingLanguages(ez.Languages, project.TargetLangs); len(missing) > 0 {
		fmt.Printf("! Configured target languages missing in the project: %s\n", strings.Join(missing, ", "))
	}
	if ez.ProjectID == "" {
		fmt.Printf("  → set EZTRANSLATE_PROJECT_ID=%s\n", project.ID)
	}

	// 3. Webhook
	if ez.CallbackURL == "" {
		fmt.Println("! EZTRANSLATE_CALLBACK_URL is empty, skipping webhook setup")
		return nil
	}
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to connect to database (needed to store the webhook secret): %w", err)
	}
	defer db.Close()

	return ensureWebhook(ctx, client, db.Queries, project.ID, ez.CallbackURL, ez.WebhookSecret != "")
}

func findProject(ctx context.Context, client *eztranslate.Client, id, name string) (*eztranslate.Project, error) {
	if id != "" {
		p, err := client.GetProject(ctx, id)
		if eztranslate.IsAPIError(err, "not_found") {
			return nil, nil
		}
		return p, err
	}
	projects, err := client.ListProjects(ctx, name)
	if err != nil {
		return nil, err
	}
	for i := range projects {
		if strings.EqualFold(projects[i].Name, name) {
			return &projects[i], nil
		}
	}
	return nil, nil
}

func missingLanguages(want, have []string) []string {
	var missing []string
	for _, l := range want {
		if !slices.ContainsFunc(have, func(h string) bool { return strings.EqualFold(h, l) }) {
			missing = append(missing, l)
		}
	}
	return missing
}

func ensureWebhook(ctx context.Context, client *eztranslate.Client, store eztranslate.SecretStore, projectID, callbackURL string, envOverride bool) error {
	webhooks, err := client.ListWebhooks(ctx)
	if err != nil {
		return fmt.Errorf("failed to list webhooks: %w", err)
	}

	input := eztranslate.WebhookInput{
		CallbackURL: callbackURL,
		Events:      []string{eztranslate.EventJobCompleted},
		ProjectID:   &projectID,
		Status:      "active",
	}

	var webhook *eztranslate.Webhook
	for i := range webhooks {
		w := &webhooks[i]
		if w.CallbackURL == callbackURL && w.ProjectID != nil && *w.ProjectID == projectID {
			webhook = w
			break
		}
	}

	if webhook == nil {
		desc := "Wayfarer translations import"
		input.Description = &desc
		webhook, err = client.CreateWebhook(ctx, input)
		if err != nil {
			return fmt.Errorf("failed to create webhook: %w", err)
		}
		fmt.Printf("✓ Webhook created: %s → %s\n", webhook.ID, callbackURL)
		if err := storeSecret(ctx, store, webhook.SigningSecret, envOverride); err != nil {
			return err
		}
	} else {
		fmt.Printf("✓ Webhook exists: %s → %s (status: %s)\n", webhook.ID, callbackURL, webhook.Status)
		if webhook.Status != "active" || !slices.Contains(webhook.Events, eztranslate.EventJobCompleted) {
			input.Description = webhook.Description
			if webhook, err = client.UpdateWebhook(ctx, webhook.ID, input); err != nil {
				return fmt.Errorf("failed to update webhook: %w", err)
			}
			fmt.Printf("✓ Webhook re-activated with events %v\n", webhook.Events)
		}

		stored, err := eztranslate.LoadWebhookSecret(ctx, store)
		if err != nil {
			return err
		}
		if stored == "" && !envOverride {
			// The secret is only returned on create and rotate, so rotate to get one to store.
			// The old secret keeps working for 24 hours.
			rotated, err := client.RotateWebhookSecret(ctx, webhook.ID)
			if err != nil {
				return fmt.Errorf("failed to rotate webhook secret: %w", err)
			}
			fmt.Println("✓ No secret stored, rotated the webhook secret")
			if err := storeSecret(ctx, store, rotated.SigningSecret, envOverride); err != nil {
				return err
			}
		} else {
			fmt.Println("✓ Webhook secret already configured")
		}
	}

	delivery, err := client.TestWebhook(ctx, webhook.ID)
	if err != nil {
		return fmt.Errorf("failed to send test event: %w", err)
	}
	status := "?"
	if delivery.ResponseStatus != nil {
		status = fmt.Sprint(*delivery.ResponseStatus)
	}
	fmt.Printf("✓ Test event sent: delivery %s, status %s, response %s\n", delivery.ID, delivery.Status, status)
	if delivery.Error != nil {
		fmt.Printf("  error: %s\n", *delivery.Error)
	}
	return nil
}

func storeSecret(ctx context.Context, store eztranslate.SecretStore, secret string, envOverride bool) error {
	if secret == "" {
		return fmt.Errorf("EZTranslate returned no signing secret")
	}
	if err := eztranslate.SaveWebhookSecret(ctx, store, secret); err != nil {
		return err
	}
	fmt.Printf("✓ Webhook secret stored in settings (%s)\n", eztranslate.WebhookSecretSettingKey)
	if envOverride {
		fmt.Println("! EZTRANSLATE_WEBHOOK_SECRET is set and overrides the stored secret - remove it")
	}
	return nil
}
