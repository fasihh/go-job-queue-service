package job

import (
	"errors"
	"example/job-queue/internal/logger"
	"math/rand"
	"time"
)

type JobQueue struct {
	workers  uint
	jobChan  chan *Job
	quitChan chan struct{}
}

func NewJobQueue(workers uint, buffer uint) *JobQueue {
	return &JobQueue{
		workers:  workers,
		jobChan:  make(chan *Job, buffer),
		quitChan: make(chan struct{}),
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
	q.quitChan <- struct{}{}
	close(q.quitChan)
}

func (q *JobQueue) worker() {
	for {
		select {
		case <-q.quitChan:
			return

		case j := <-q.jobChan:
			q.process(j)
		}
	}
}

func (q *JobQueue) process(j *Job) {
	j.MarkProcessing()
	LogJobProcessing(logger.Logger, j)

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
			LogJobFailed(logger.Logger, j)
			return
		}

		j.MarkRetry(errors.New("failed to complete job, retrying"))
		LogJobRetry(logger.Logger, j)
		go func(j *Job) {
			time.Sleep(2 * time.Second)
			q.Enqueue(j)
		}(j)

		return
	}

	j.MarkCompleted()
	LogJobCompleted(logger.Logger, j)
}
