package workers

import (
	"backend/config"
	"backend/jobs"
	"backend/pipeline"
	"backend/services"
	"log"
	"os"
)

var ImageQueue = make(chan jobs.ImageJob, 100)

func StartImageWorker(cfg *config.Config, postSvc *services.PostService) {
	processedDir := cfg.ProcessedDir()

	go func() {
		for job := range ImageQueue {
			if err := os.MkdirAll(processedDir, 0755); err != nil {
				log.Printf("MKDIR ERROR post_id=%d: %v", job.PostID, err)
				continue
			}

			imageURL, err := pipeline.ProcessImage(job.TmpPath, processedDir, job.Output)
			if err != nil {
				log.Printf("IMAGE ERROR post_id=%d: %v", job.PostID, err)
				continue
			}

			if err := postSvc.UpdatePostImageURL(job.PostID, imageURL); err != nil {
				log.Printf("DB ERROR post_id=%d: %v", job.PostID, err)
				continue
			}

			_ = os.Remove(job.TmpPath)
			log.Printf("SUCCESS post_id=%d", job.PostID)
		}
	}()
}
