package job

import "sync"

type JobStore struct {
	mu   sync.RWMutex
	jobs map[UUID]*Job
}

func NewJobStore() *JobStore {
	return &JobStore{
		mu:   sync.RWMutex{},
		jobs: make(map[UUID]*Job),
	}
}

func (s *JobStore) Add(j *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[j.ID] = j
}

func (s *JobStore) Get(id UUID) *Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.jobs[id]
}

func (s *JobStore) Set(j *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[j.ID] = j
}

func (s *JobStore) All() []*Job {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]*Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		out = append(out, job)
	}

	return out
}
