# 🗂️ File Organizer CLI

A **command-line tool written in Go** that helps you automatically organize files inside a directory based on their file types.  
Built using [Cobra](https://github.com/spf13/cobra) for a modern, user-friendly CLI structure and supports **concurrent processing** for better performance.

---

## 🚀 Features

- 🧠 **Auto categorize files** into folders such as Documents, Photos, Music, Videos, Archives, etc.
- ⚡ **Concurrent file moving** using goroutines for fast processing.
- 📊 **Live progress bar** to monitor organization progress in real-time.
- 🏷️ **Customizable categories** (easy to add or modify).
- 🧩 Built with [Cobra](https://github.com/spf13/cobra) for clean command architecture.
- 🧰 Written 100% in Go.

---
## 🏗️ Project Structure
```
file-organizer/
├── cmd/
│ ├── root.go # Root command definition
│ └── organizer.go # "organizer" subcommand logic
├── go.mod
└── main.go # Entry point
```
---
## 🧰 Development
Run locally
```bash
   go run main.go organizer --path /target/directory
```
---
## 📦 Example Folder Result
After running the tool, your target directory will be organized like this:
```
/target/directory
├── Documents/
│   ├── report.pdf
│   └── notes.txt
├── Photos/
│   ├── vacation.jpg
│   └── family.png
├── Music/
│   ├── song.mp3
│   └── album.flac
├── Videos/
│   ├── movie.mp4    
│   └── clip.avi
└── Archives/
    ├── backup.zip
    └── data.tar.gz
```
