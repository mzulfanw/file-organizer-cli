package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var dirPath string
var workerCount int

var categories = map[string][]string{
	"Documents": {".doc", ".docx", ".pdf", ".txt", ".pptx"},
	"Photos":    {".jpg", ".jpeg", ".png", ".gif"},
	"Videos":    {".mp4", ".mkv", ".mov"},
	"Music":     {".mp3", ".wav", ".flac"},
	"Archives":  {".zip", ".rar", ".tar", ".gz"},
}

func getCategory(ext string) string {
	for category, exts := range categories {
		for _, e := range exts {
			if e == ext {
				return category
			}
		}
	}
	return "Others"
}

type fileJob struct {
	srcPath string
	name    string
	ext     string
}

var organizerCmd = &cobra.Command{
	Use:   "organizer",
	Short: "Organize files in a specified directory",
	Long: `Organize files in a specified directory based on their types.
You can specify the target directory and the organization criteria.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if dirPath == "" {
			return fmt.Errorf("Flag --dir is required")
		}

		stat, err := os.Stat(dirPath)
		if os.IsNotExist(err) {
			return fmt.Errorf("The specified directory does not exist: %s", dirPath)
		}
		if !stat.IsDir() {
			return fmt.Errorf("The specified path is not a directory: %s", dirPath)
		}
		fmt.Printf("📂 Scanning directory: %s\n", dirPath)

		var files []fileJob
		err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				ext := strings.ToLower(filepath.Ext(info.Name()))
				files = append(files, fileJob{
					srcPath: path,
					name:    info.Name(),
					ext:     ext,
				})
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("error while scanning: %v", err)
		}

		total := len(files)
		if total == 0 {
			fmt.Println("No files found to organize.")
			return nil
		}

		fmt.Printf("🧾 Found %d files to organize.\n", total)

		bar := progressbar.NewOptions(total,
			progressbar.OptionSetDescription("Organizing files..."),
			progressbar.OptionSetWriter(os.Stdout),
			progressbar.OptionShowCount(),
			progressbar.OptionSetWidth(20),
			progressbar.OptionThrottle(65*time.Millisecond),
			progressbar.OptionSetRenderBlankState(true),
			progressbar.OptionFullWidth(),
		)

		fileCh := make(chan fileJob, 100)
		var wg sync.WaitGroup
		var movedCount int32

		for i := 0; i < workerCount; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for job := range fileCh {
					category := getCategory(job.ext)

					targetDir := filepath.Join(dirPath, category)
					targetPath := filepath.Join(targetDir, job.name)

					_ = os.MkdirAll(targetDir, os.ModePerm)
					_ = os.Rename(job.srcPath, targetPath)

					atomic.AddInt32(&movedCount, 1)
					bar.Add(1)
				}
			}(i + 1)
		}
		for _, job := range files {
			fileCh <- job
		}
		close(fileCh)
		wg.Wait()

		bar.Finish()
		fmt.Printf("\n🎉 Done! Organized %d files into categorized folders.\n", movedCount)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(organizerCmd)
	organizerCmd.Flags().StringVarP(&dirPath, "dir", "d", "", "Directory containing files to be organized")
	organizerCmd.Flags().IntVarP(&workerCount, "workers", "w", 10, "Number of concurrent workers (default: 10)")
}
