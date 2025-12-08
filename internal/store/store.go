package store

import (
	"example/job-queue/internal/job"
	"example/job-queue/internal/persistence"
	"time"
)

type JobStore struct {
	persistence *persistence.FilePersistence
}

func NewJobStore(path string) (*JobStore, error) {
	codec := persistence.NewJSONCodec()
	fp, err := persistence.NewFilePersistence(path, codec)
	if err != nil {
		return nil, err
	}

	const INTERVAL_DURATION = 30
	interval := time.Duration(INTERVAL_DURATION * time.Second)
	fp.StartFlushLoop(interval)

	return &JobStore{
		persistence: fp,
	}, nil
}

func (s *JobStore) Get(id job.UUID) (*job.Job, bool, error) {
	return s.persistence.Load(id)
}

func (s *JobStore) Set(j *job.Job) error {
	return s.persistence.Save(j)
}

func (s *JobStore) Delete(id job.UUID) error {
	return s.persistence.Delete(id)
}

func (s *JobStore) All() ([]*job.Job, error) {
	return s.persistence.LoadAll()
}

func (s *JobStore) Close() error {
	return s.persistence.Close()
}
