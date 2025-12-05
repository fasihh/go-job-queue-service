package job

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"go.uber.org/zap"
)

type JobQueue struct {
	workers  uint
	jobChan  chan *Job
	quitChan chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	logger   *zap.Logger
}

func NewJobQueue(workers uint, buffer uint, logger *zap.Logger) *JobQueue {
	ctx, cancel := context.WithCancel(context.Background())

	return &JobQueue{
		workers:  workers,
		jobChan:  make(chan *Job, buffer),
		quitChan: make(chan struct{}),
		ctx:      ctx,
		cancel:   cancel,
		logger:   logger,
	}
}

func (q *JobQueue) Enqueue(j *Job) {
	q.jobChan <- j
}

func (q *JobQueue) Start() {
	for range q.workers {
		go q.worker()
	}
}

func (q *JobQueue) Shutdown() {
	q.cancel()
	close(q.quitChan)
}

func (q *JobQueue) worker() {
	for {
		select {
		case <-q.ctx.Done():
			return

		case j := <-q.jobChan:
			q.process(j)
		}
	}
}

func (q *JobQueue) process(j *Job) {
	j.MarkProcessing()
	LogJobProcessing(q.logger, j)

	randTime := rand.Int31() % 1000
	switch j.Type {
	case Email:
		time.Sleep(time.Duration(500+randTime) * time.Millisecond)
	case Image:
		time.Sleep(time.Duration(1500+randTime) * time.Millisecond)
	}

	randErr := rand.Int31() % 10
	if randErr < 2 {
		if j.AttemptsMade >= j.MaxAttempts {
			j.MarkFailed(errors.New("failed to complete job after max tries"))
			LogJobFailed(q.logger, j)
			return
		}

		j.MarkRetry(errors.New("failed to complete job, retrying"))
		LogJobRetry(q.logger, j)
		go func(j *Job) {
			time.Sleep(2 * time.Second)
			q.Enqueue(j)
		}(j)

		return
	}

	j.MarkCompleted()
	LogJobCompleted(q.logger, j)
}
