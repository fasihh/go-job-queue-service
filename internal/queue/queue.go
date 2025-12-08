package queue

import (
	"context"
	"encoding/json"
	"errors"
	"example/job-queue/internal/config"
	"example/job-queue/internal/job"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// delay multiplier for failed jobs
const DELAY_MULTIPLIER = 2

type JobStore interface {
	Set(j *job.Job) error
	All() ([]*job.Job, error)
}

type JobQueue struct {
	cfg       *config.Config
	jobChan   chan *job.Job
	ctx       context.Context
	cancel    context.CancelFunc
	store     JobStore
	mu        sync.RWMutex
	wg        sync.WaitGroup
	closeOnce sync.Once
	closed    bool // boolean to see if job channel is closed
}

func NewJobQueue(cfg *config.Config, store JobStore) *JobQueue {
	ctx, cancel := context.WithCancel(context.Background())

	return &JobQueue{
		cfg:     cfg,
		jobChan: make(chan *job.Job, cfg.QueueBuffer),
		store:   store,
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (q *JobQueue) LoadPending() error {
	jobs, err := q.store.All()
	if err != nil {
		return err
	}

	for i := range jobs {
		if jobs[i].Status != job.Pending {
			continue
		}

		if err := q.Enqueue(jobs[i]); err != nil {
			return err
		}
	}

	return nil
}

func (q *JobQueue) Enqueue(j *job.Job) error {
	q.mu.RLock()
	isClosed := q.closed
	q.mu.RUnlock()

	if isClosed {
		return errors.New("queue is closed")
	}

	q.wg.Add(1)
	select {
	case q.jobChan <- j:
		return nil
	case <-q.ctx.Done():
		q.wg.Done()
		return errors.New("queue is shutting down")
	}
}

func (q *JobQueue) Start() error {
	err := q.LoadPending()
	if err != nil {
		return err
	}

	for id := range q.cfg.WorkerCount {
		go q.worker(id + 1)
	}

	return nil
}

func (q *JobQueue) Shutdown() {
	q.closeOnce.Do(func() {
		q.cancel() // cancel all

		q.mu.Lock()
		q.closed = true
		close(q.jobChan)
		q.mu.Unlock()

		q.wg.Wait() // wait for processing/pending
	})
}

func (q *JobQueue) scheduleRetry(j *job.Job) {
	delaySeconds := DELAY_MULTIPLIER * (j.AttemptsMade + 1)

	go func() {
		timer := time.NewTimer(time.Duration(delaySeconds) * time.Second)
		defer timer.Stop()

		select {
		case <-timer.C:
			if err := q.Enqueue(j); err != nil {
				j.MarkFailed(err)
				q.store.Set(j)
			}
		case <-q.ctx.Done():
			q.store.Set(j)
		}
	}()
}

func (q *JobQueue) worker(workerId uint) {
	for j := range q.jobChan {
		q.process(workerId, j)
		q.wg.Done()
	}
}

func (q *JobQueue) predictions(values [4]float32) (string, error) {
	payload, _ := json.Marshal(values)

	pythonBin := `.\python\.venv\Scripts\python.exe`
	cmd := exec.Command(pythonBin, `.\python\main.py`)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}

	stdin.Write(payload)
	stdin.Close()

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.New("python error: " + string(out))
	}

	return strings.TrimSpace(string(out)), nil
}

func (q *JobQueue) process(workerId uint, j *job.Job) {
	j.MarkProcessing()
	q.store.Set(j)
	job.LogJobProcessing(workerId, j)

	result, err := q.predictions(j.Payload)

	if err != nil {
		if j.AttemptsMade >= j.MaxAttempts {
			j.MarkFailed(errors.New(err.Error()))
			q.store.Set(j)
			job.LogJobFailed(workerId, j)
			return
		}

		j.MarkRetry(errors.New(err.Error()))
		q.store.Set(j)
		job.LogJobRetry(workerId, j)
		q.scheduleRetry(j)

		return
	}

	j.MarkCompleted(result)
	q.store.Set(j)
	job.LogJobCompleted(workerId, j)
}
