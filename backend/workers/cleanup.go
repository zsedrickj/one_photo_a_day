package workers

import (
	"log"

	"backend/services"

	"github.com/robfig/cron/v3"
)

func StartCleanupWorker(postSvc *services.PostService) {
	c := cron.New()

	c.AddFunc("@hourly", func() {
		rows, err := postSvc.DeleteExpiredPosts()
		if err != nil {
			log.Printf("[cleanup] Error deleting old posts: %v", err)
			return
		}
		if rows > 0 {
			log.Printf("[cleanup] Deleted %d expired posts.", rows)
		}
	})

	c.Start()
	log.Println("Cleanup worker started (runs every hour).")
}
