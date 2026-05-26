package workers

import (
	"backend/database"
	"backend/jobs"
	"backend/pipeline"
	"log"
	"os"
)

var ImageQueue = make(chan jobs.ImageJob, 100)

func StartImageWorker() {
	go func() {
		for job := range ImageQueue {

			// =========================
			// AUTO-CREATE FOLDER KUNG WALA PA
			// =========================
			if err := os.MkdirAll("uploads/processed", 0755); err != nil {
				log.Printf("MKDIR ERROR post_id=%d: %v", job.PostID, err)
				continue
			}

			// =========================
			// PROCESS IMAGE
			// =========================
			imageURL, err := pipeline.ProcessImage(
				job.TmpPath,
				"uploads/processed",
				job.Output,
			)

			if err != nil {
				log.Printf("IMAGE ERROR post_id=%d: %v", job.PostID, err)
				continue
			}

			// =========================
			// UPDATE DB WITH FINAL IMAGE
			// =========================
			_, err = database.DB.Exec(`
				UPDATE posts
				SET image_url = $1,
				    updated_at = NOW()
				WHERE id = $2
			`, imageURL, job.PostID)

			if err != nil {
				log.Printf("DB ERROR post_id=%d: %v", job.PostID, err)
				continue
			}

			// =========================
			// CLEAN TEMP FILE
			// =========================
			_ = os.Remove(job.TmpPath)

			log.Printf("SUCCESS post_id=%d", job.PostID)
		}
	}()
}