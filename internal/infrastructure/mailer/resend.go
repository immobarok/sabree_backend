package mailer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/resend/resend-go/v2"
)

type Mailer interface {
	Send(ctx context.Context, to, subject, html string) error
}

type ResendMailer struct {
	client *resend.Client
	from   string
	log    *slog.Logger
}

func New(apiKey, from string, log *slog.Logger) *ResendMailer {
	var client *resend.Client
	if apiKey != "" {
		client = resend.NewClient(apiKey)
	}
	return &ResendMailer{
		client: client,
		from:   from,
		log:    log,
	}
}

func (m *ResendMailer) Send(ctx context.Context, to, subject, html string) error {
	if m.client == nil {
		m.log.Warn("resend api key not set, logging email instead",
			slog.String("to", to),
			slog.String("subject", subject),
			slog.String("body", html),
		)
		return nil
	}

	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	}

	if _, err := m.client.Emails.SendWithContext(ctx, params); err != nil {
		return fmt.Errorf("send email via resend: %w", err)
	}
	return nil
}
