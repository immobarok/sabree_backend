package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"sabree/internal/infrastructure/mailer"
)

type SendEmailArgs struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	HTML    string `json:"html"`
}

func (SendEmailArgs) Kind() string {
	return "send_email"
}

type SendEmailWorker struct {
	river.WorkerDefaults[SendEmailArgs]
	mailer mailer.Mailer
}

func NewSendEmailWorker(m mailer.Mailer) *SendEmailWorker {
	return &SendEmailWorker{mailer: m}
}

func (w *SendEmailWorker) Work(ctx context.Context, job *river.Job[SendEmailArgs]) error {
	return w.mailer.Send(ctx, job.Args.To, job.Args.Subject, job.Args.HTML)
}
