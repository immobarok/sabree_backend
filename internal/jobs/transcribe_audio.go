package jobs

import (
	"context"
	"encoding/base64"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"sabree/internal/infrastructure/ai"
)

type TranscribeAudioArgs struct {
	ProjectID      string `json:"project_id"`
	EvidenceItemID string `json:"evidence_item_id"`
	Filename       string `json:"filename"`
	AudioBase64    string `json:"audio_base64"`
}

func (TranscribeAudioArgs) Kind() string {
	return "transcribe_audio"
}

type TranscribeAudioWorker struct {
	river.WorkerDefaults[TranscribeAudioArgs]
	db *pgxpool.Pool
	ai ai.Client
}

func NewTranscribeAudioWorker(db *pgxpool.Pool, aiClient ai.Client) *TranscribeAudioWorker {
	return &TranscribeAudioWorker{db: db, ai: aiClient}
}

func (w *TranscribeAudioWorker) Work(ctx context.Context, job *river.Job[TranscribeAudioArgs]) error {
	audioBytes, err := base64.StdEncoding.DecodeString(job.Args.AudioBase64)
	if err != nil {
		return err
	}

	transcript, err := w.ai.Transcribe(ctx, job.Args.Filename, audioBytes)
	if err != nil {
		return err
	}

	excerpt := transcript
	if len(excerpt) > 280 {
		excerpt = excerpt[:280]
	}

	_, err = w.db.Exec(ctx, `
		UPDATE evidence_items
		SET extracted_text = $3,
		    excerpt = COALESCE(NULLIF(excerpt, ''), $4)
		WHERE project_id = $1 AND id = $2
	`, job.Args.ProjectID, job.Args.EvidenceItemID, transcript, excerpt)
	return err
}
