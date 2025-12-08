package handlers

import (
	"example/job-queue/internal/job"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateJob(deps HandlerDeps) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req struct {
			Payload     [4]float32 `json:"payload" binding:"required"`
			MaxAttempts uint       `json:"max_attempts"`
		}

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(
				http.StatusBadRequest,
				gin.H{"error": "Invalid request body"},
			)
			return
		}

		var j *job.Job
		if req.MaxAttempts == 0 {
			j = job.NewJob(req.Payload, deps.GetConfig())
		} else {
			j = job.NewJobWithMaxAttempts(req.Payload, req.MaxAttempts)
		}

		store := deps.GetStore()
		if err := store.Set(j); err != nil {
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{"error": err.Error()},
			)
			return
		}

		job.LogJobCreated(j)

		queue := deps.GetQueue()
		queue.Enqueue(j)

		ctx.JSON(
			http.StatusCreated,
			gin.H{
				"message": "success",
				"id":      j.ID,
			},
		)
	}
}

func GetJobByID(deps HandlerDeps) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")

		store := deps.GetStore()
		job, ok, err := store.Get(job.UUID(id))
		if err != nil {
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{"error": err.Error()},
			)
			return
		}

		if !ok {
			ctx.JSON(
				http.StatusNotFound,
				gin.H{"error": "Job by this ID does not exist"},
			)
			return
		}

		ctx.JSON(
			http.StatusOK,
			gin.H{
				"message": "success",
				"job":     *job,
				"delta":   job.UpdatedAt.Sub(job.UpdatedAt).Seconds(),
			},
		)
	}
}

func GetAllJobs(deps HandlerDeps) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		store := deps.GetStore()

		jobs, err := store.All()
		if err != nil {
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{"error": err.Error()},
			)
			return
		}

		var filteredJobs []*job.Job
		q := job.JobStatus(ctx.Query("status"))
		if job.IsValidJobStatus(q) {
			filteredJobs = make([]*job.Job, 0, len(jobs))
			for i := range jobs {
				if jobs[i].Status == q {
					filteredJobs = append(filteredJobs, jobs[i])
				}
			}
		} else {
			filteredJobs = jobs
		}

		ctx.JSON(
			http.StatusOK,
			gin.H{
				"message": "success",
				"length":  len(filteredJobs),
				"jobs":    filteredJobs,
			},
		)
	}
}
