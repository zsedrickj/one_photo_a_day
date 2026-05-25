package workers

import (
	"backend/database"
	"backend/jobs"
	"backend/pipeline"
	"os"
)

var ImageQueue = make(chan jobs.ImageJob, 100)

func StartImageWorker() {
	go func() {
		for job := range ImageQueue {

			imageURL, err := pipeline.ProcessImage(
				job.TmpPath,
				"uploads/processed",
				job.Output,
			)

			if err == nil {
				database.DB.Exec(`
					UPDATE posts
					SET image_url = $1
					WHERE id = $2
				`, imageURL, job.PostID)
			}

			os.Remove(job.TmpPath)
		}
	}()
}