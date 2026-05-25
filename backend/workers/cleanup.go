package workers

import (
	"log"

	"github.com/robfig/cron/v3"
	"backend/database"
)

func StartCleanupWorker() {
    c := cron.New()

    // Run every hour
    c.AddFunc("@hourly", func() {
        result, err := database.DB.Exec(
            `DELETE FROM posts WHERE created_at < NOW() - INTERVAL '7 days'`,
        )
        if err != nil {
            log.Printf("[cleanup] Error deleting old posts: %v", err)
            return
        }
        rows, _ := result.RowsAffected()
        if rows > 0 {
            log.Printf("[cleanup] Deleted %d expired posts.", rows)
        }
    })

    c.Start()
    log.Println("Cleanup worker started (runs every hour).")
}