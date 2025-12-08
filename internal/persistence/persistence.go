package persistence

import (
	"example/job-queue/internal/job"
	"example/job-queue/internal/logger"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type FilePersistence struct {
	path      string
	mu        sync.RWMutex
	codec     Codec
	jobs      map[job.UUID]job.Job
	quitChan  chan struct{}
	closeOnce sync.Once
}

func NewFilePersistence(path string, codec Codec) (*FilePersistence, error) {
	fp := &FilePersistence{
		path:     path,
		codec:    codec,
		quitChan: make(chan struct{}),
	}

	jm, err := fp.loadJobs()
	if err != nil {
		return nil, err
	}
	fp.jobs = jm

	return fp, nil
}

type jsonFile struct {
	Jobs map[job.UUID]job.Job `json:"jobs"`
}

func (fp *FilePersistence) loadJobs() (map[job.UUID]job.Job, error) {
	content, err := os.ReadFile(fp.path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[job.UUID]job.Job{}, nil
		}
		return nil, err
	}

	if len(content) == 0 {
		return map[job.UUID]job.Job{}, nil
	}

	var jsonData jsonFile
	if err := fp.codec.Unmarshal(content, &jsonData); err != nil {
		return nil, err
	}

	if jsonData.Jobs == nil {
		jsonData.Jobs = map[job.UUID]job.Job{}
	}
	return jsonData.Jobs, nil
}

func (fp *FilePersistence) saveJobs(jobMap map[job.UUID]job.Job) error {
	jsonData := jsonFile{Jobs: jobMap}

	content, err := fp.codec.Marshal(jsonData)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(fp.path), 0755); err != nil {
		return err
	}

	if err := os.WriteFile(fp.path, content, 0644); err != nil {
		return err
	}
	return nil
}

func (fp *FilePersistence) StartFlushLoop(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fp.mu.RLock()
				snapshot := maps.Clone(fp.jobs)
				fp.mu.RUnlock()

				if err := fp.saveJobs(snapshot); err != nil {
					fmt.Println("flush save failed:", err)
				}

			case <-fp.quitChan:
				return
			}
		}
	}()
}

func (fp *FilePersistence) Close() error {
	var err error
	fp.closeOnce.Do(func() {
		logger.Logger.Info("Exiting flush routine and saving jobs...")

		close(fp.quitChan)
		fp.mu.RLock()
		snapshot := maps.Clone(fp.jobs)
		fp.mu.RUnlock()

		err = fp.saveJobs(snapshot)
		if err != nil {
			logger.Logger.Warn(fmt.Sprintf("Error while saving Jobs: %v", err.Error()))
		} else {
			logger.Logger.Info("Jobs saved successfully")
		}
	})
	return err
}

func (fp *FilePersistence) LoadAll() ([]*job.Job, error) {
	fp.mu.RLock()
	defer fp.mu.RUnlock()

	jobs := make([]*job.Job, 0, len(fp.jobs))
	for id := range fp.jobs {
		j := fp.jobs[id]
		jobs = append(jobs, &j)
	}
	return jobs, nil
}

func (fp *FilePersistence) Load(id job.UUID) (*job.Job, bool, error) {
	fp.mu.RLock()
	defer fp.mu.RUnlock()

	j, ok := fp.jobs[id]
	if !ok {
		return nil, false, nil
	}
	return &j, true, nil
}

func (fp *FilePersistence) Save(job *job.Job) error {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	fp.jobs[job.ID] = *job
	return nil
}

func (fp *FilePersistence) Delete(id job.UUID) error {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	delete(fp.jobs, id)
	return nil
}
