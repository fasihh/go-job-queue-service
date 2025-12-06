package handlers

import (
	"example/job-queue/internal/job"
	"example/job-queue/internal/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateJob(deps HandlerDeps) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req struct {
			Type        job.JobType `json:"type" binding:"required"`
			MaxAttempts uint        `json:"max_attempts"`
		}

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(
				http.StatusBadRequest,
				gin.H{"error": "Invalid request body"},
			)
			return
		}

		if !job.IsValidJobType(req.Type) {
			ctx.JSON(
				http.StatusBadRequest,
				gin.H{"error": "Invalid type"},
			)
			return
		}

		var j *job.Job
		if req.MaxAttempts == 0 {
			j = job.NewJob(req.Type, deps.GetConfig())
		} else {
			j = job.NewJobWithMaxAttempts(req.Type, req.MaxAttempts)
		}

		store := deps.GetStore()
		store.Add(j)

		job.LogJobCreated(logger.Logger, j)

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
		job := store.Get(job.UUID(id))

		if job == nil {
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
			},
		)
	}
}

func GetAllJobs(deps HandlerDeps) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		store := deps.GetStore()

		jobs := store.All()

		ctx.JSON(
			http.StatusOK,
			gin.H{
				"message": "success",
				"jobs":    jobs,
			},
		)
	}
}
