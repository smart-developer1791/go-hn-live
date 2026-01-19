# 📡 HN Live

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![SSE](https://img.shields.io/badge/SSE-Real--time-FF6600?style=for-the-badge&logo=lightning&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-CSS-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)

Real-time Hacker News story stream built with Go, Server-Sent Events, and Tailwind CSS.

## ✨ Features

- 🔴 **Live streaming** of Hacker News stories via SSE
- 📂 **Multiple categories**: Top, New, Best, Ask HN, Show HN, Jobs
- 📊 **Real-time stats**: story count, total points, average score
- 🎨 **Beautiful dark UI** with HN orange accents
- ⚡ **Lightweight** single binary deployment
- 🔗 **Direct links** to articles and HN discussions

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go + Chi Router |
| Streaming | Server-Sent Events |
| Frontend | Tailwind CSS |
| API | Hacker News Firebase API |

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-hn-live
cd go-hn-live
```

Initialize dependencies and run:

```bash
go mod tidy
go run .
```

Open your browser:

```text
http://localhost:8080
```

## 📁 Project Structure

```text
go-hn-live/
├── main.go          # Application entry point
├── go.mod           # Go module file
├── render.yaml      # Render deployment config
├── .gitignore       # Git ignore rules
└── README.md        # Documentation
```

## 🔌 API Endpoints

| Endpoint | Description |
|----------|-------------|
| `GET /` | Main web interface |
| `GET /stream?category=top` | SSE story stream |
| `GET /health` | Health check endpoint |

### Stream Categories

- `top` - Top stories (default)
- `new` - Newest stories
- `best` - Best stories
- `ask` - Ask HN posts
- `show` - Show HN posts
- `job` - Job postings

## 🌐 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |

## 📡 SSE Event Format

```json
{
  "ID": 12345678,
  "Title": "Show HN: My new project",
  "URL": "https://example.com",
  "Domain": "example.com",
  "By": "username",
  "Score": 142,
  "Comments": 53,
  "TimeAgo": "2 hours ago",
  "HNLink": "https://news.ycombinator.com/item?id=12345678"
}
```

## 🎯 Dependencies

```text
github.com/go-chi/chi/v5 - Lightweight HTTP router
```

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
