package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	hnAPIBase    = "https://hacker-news.firebaseio.com/v0"
	fetchDelay   = 3 * time.Second
	storyBatch   = 8
)

type Story struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	By          string `json:"by"`
	Score       int    `json:"score"`
	Descendants int    `json:"descendants"`
	Time        int64  `json:"time"`
	Type        string `json:"type"`
	Text        string `json:"text"`
}

type StoryDisplay struct {
	ID          int
	Title       string
	URL         string
	Domain      string
	By          string
	Score       int
	Comments    int
	TimeAgo     string
	HNLink      string
	IsAsk       bool
	IsShow      bool
	Text        string
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", handleHome)
	r.Get("/stream", handleStream)
	r.Get("/health", handleHealth)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 HN Live starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(htmlTemplate))
	tmpl.Execute(w, nil)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func handleStream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	category := r.URL.Query().Get("category")
	if category == "" {
		category = "top"
	}

	ctx := r.Context()
	seenIDs := make(map[int]bool)
	var mu sync.Mutex

	for {
		select {
		case <-ctx.Done():
			return
		default:
			stories := fetchStories(category, seenIDs, &mu)
			
			for _, story := range stories {
				display := formatStory(story)
				data, _ := json.Marshal(display)
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
				
				time.Sleep(800 * time.Millisecond)
			}

			if len(stories) == 0 {
				fmt.Fprintf(w, "event: heartbeat\ndata: {\"status\":\"waiting\"}\n\n")
				flusher.Flush()
			}

			time.Sleep(fetchDelay)
		}
	}
}

func fetchStories(category string, seen map[int]bool, mu *sync.Mutex) []Story {
	endpoint := getEndpoint(category)
	
	resp, err := httpClient.Get(fmt.Sprintf("%s/%s.json", hnAPIBase, endpoint))
	if err != nil {
		log.Printf("Error fetching story IDs: %v", err)
		return nil
	}
	defer resp.Body.Close()

	var ids []int
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		log.Printf("Error decoding IDs: %v", err)
		return nil
	}

	var stories []Story
	count := 0

	for _, id := range ids {
		if count >= storyBatch {
			break
		}

		mu.Lock()
		if seen[id] {
			mu.Unlock()
			continue
		}
		seen[id] = true
		mu.Unlock()

		story := fetchStory(id)
		if story != nil && story.Title != "" {
			stories = append(stories, *story)
			count++
		}
	}

	return stories
}

func getEndpoint(category string) string {
	switch category {
	case "new":
		return "newstories"
	case "best":
		return "beststories"
	case "ask":
		return "askstories"
	case "show":
		return "showstories"
	case "job":
		return "jobstories"
	default:
		return "topstories"
	}
}

func fetchStory(id int) *Story {
	resp, err := httpClient.Get(fmt.Sprintf("%s/item/%d.json", hnAPIBase, id))
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var story Story
	if err := json.NewDecoder(resp.Body).Decode(&story); err != nil {
		return nil
	}

	return &story
}

func formatStory(s Story) StoryDisplay {
	domain := extractDomain(s.URL)
	
	return StoryDisplay{
		ID:       s.ID,
		Title:    s.Title,
		URL:      s.URL,
		Domain:   domain,
		By:       s.By,
		Score:    s.Score,
		Comments: s.Descendants,
		TimeAgo:  timeAgo(s.Time),
		HNLink:   fmt.Sprintf("https://news.ycombinator.com/item?id=%d", s.ID),
		IsAsk:    len(s.URL) == 0 && len(s.Text) > 0,
		IsShow:   len(s.Title) > 5 && s.Title[:5] == "Show ",
		Text:     truncate(s.Text, 200),
	}
}

func extractDomain(url string) string {
	if url == "" {
		return "news.ycombinator.com"
	}
	
	start := 0
	if len(url) > 8 && url[:8] == "https://" {
		start = 8
	} else if len(url) > 7 && url[:7] == "http://" {
		start = 7
	}
	
	domain := url[start:]
	if len(domain) > 4 && domain[:4] == "www." {
		domain = domain[4:]
	}
	
	for i, c := range domain {
		if c == '/' {
			domain = domain[:i]
			break
		}
	}
	
	return domain
}

func timeAgo(timestamp int64) string {
	t := time.Unix(timestamp, 0)
	duration := time.Since(t)

	switch {
	case duration < time.Minute:
		return "just now"
	case duration < time.Hour:
		mins := int(duration.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	case duration < 24*time.Hour:
		hours := int(duration.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	default:
		days := int(duration.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>HN Live - Real-time Hacker News Stream</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script>
        tailwind.config = {
            theme: {
                extend: {
                    colors: {
                        hn: {
                            orange: '#ff6600',
                            bg: '#f6f6ef',
                            dark: '#1a1a1a',
                            gray: '#828282'
                        }
                    }
                }
            }
        }
    </script>
    <style>
        @keyframes slideIn {
            from { opacity: 0; transform: translateY(-10px); }
            to { opacity: 1; transform: translateY(0); }
        }
        .story-card { animation: slideIn 0.3s ease-out; }
        .pulse-dot {
            animation: pulse 2s infinite;
        }
        @keyframes pulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }
    </style>
</head>
<body class="bg-gray-950 text-gray-100 min-h-screen">
    <div class="max-w-4xl mx-auto px-4 py-6">
        <!-- Header -->
        <header class="mb-8">
            <div class="flex items-center justify-between mb-6">
                <div class="flex items-center gap-3">
                    <div class="w-10 h-10 bg-hn-orange rounded-lg flex items-center justify-center font-bold text-white text-xl">
                        Y
                    </div>
                    <div>
                        <h1 class="text-2xl font-bold text-white">HN Live</h1>
                        <p class="text-gray-500 text-sm">Real-time Hacker News Stream</p>
                    </div>
                </div>
                <div id="status" class="flex items-center gap-2 text-sm">
                    <span class="pulse-dot w-2 h-2 bg-green-500 rounded-full"></span>
                    <span class="text-gray-400">Connecting...</span>
                </div>
            </div>

            <!-- Category Tabs -->
            <div class="flex flex-wrap gap-2" id="tabs">
                <button onclick="switchCategory('top')" data-cat="top" 
                    class="tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-hn-orange text-white">
                    🔥 Top
                </button>
                <button onclick="switchCategory('new')" data-cat="new"
                    class="tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-gray-800 text-gray-300 hover:bg-gray-700">
                    ✨ New
                </button>
                <button onclick="switchCategory('best')" data-cat="best"
                    class="tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-gray-800 text-gray-300 hover:bg-gray-700">
                    ⭐ Best
                </button>
                <button onclick="switchCategory('ask')" data-cat="ask"
                    class="tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-gray-800 text-gray-300 hover:bg-gray-700">
                    💬 Ask HN
                </button>
                <button onclick="switchCategory('show')" data-cat="show"
                    class="tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-gray-800 text-gray-300 hover:bg-gray-700">
                    🚀 Show HN
                </button>
                <button onclick="switchCategory('job')" data-cat="job"
                    class="tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-gray-800 text-gray-300 hover:bg-gray-700">
                    💼 Jobs
                </button>
            </div>
        </header>

        <!-- Stats Bar -->
        <div class="grid grid-cols-3 gap-4 mb-6">
            <div class="bg-gray-900 rounded-xl p-4 border border-gray-800">
                <div class="text-2xl font-bold text-hn-orange" id="storyCount">0</div>
                <div class="text-xs text-gray-500 uppercase tracking-wider">Stories</div>
            </div>
            <div class="bg-gray-900 rounded-xl p-4 border border-gray-800">
                <div class="text-2xl font-bold text-blue-400" id="totalScore">0</div>
                <div class="text-xs text-gray-500 uppercase tracking-wider">Total Points</div>
            </div>
            <div class="bg-gray-900 rounded-xl p-4 border border-gray-800">
                <div class="text-2xl font-bold text-green-400" id="avgScore">0</div>
                <div class="text-xs text-gray-500 uppercase tracking-wider">Avg Score</div>
            </div>
        </div>

        <!-- Stories Container -->
        <div id="stories" class="space-y-3">
            <div class="text-center py-12 text-gray-500">
                <div class="text-4xl mb-3">📡</div>
                <p>Waiting for stories...</p>
            </div>
        </div>

        <!-- Footer -->
        <footer class="mt-12 pt-6 border-t border-gray-800 text-center text-gray-600 text-sm">
            <p>Powered by <a href="https://news.ycombinator.com" target="_blank" class="text-hn-orange hover:underline">Hacker News API</a></p>
            <p class="mt-1">Built with Go, SSE & Tailwind CSS</p>
        </footer>
    </div>

    <script>
        let eventSource = null;
        let stories = [];
        let currentCategory = 'top';

        function switchCategory(category) {
            currentCategory = category;
            stories = [];
            updateStats();
            
            document.querySelectorAll('.tab-btn').forEach(btn => {
                if (btn.dataset.cat === category) {
                    btn.className = 'tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-hn-orange text-white';
                } else {
                    btn.className = 'tab-btn px-4 py-2 rounded-lg text-sm font-medium transition-all bg-gray-800 text-gray-300 hover:bg-gray-700';
                }
            });

            document.getElementById('stories').innerHTML = 
                '<div class="text-center py-12 text-gray-500">' +
                '<div class="text-4xl mb-3">📡</div>' +
                '<p>Loading ' + category + ' stories...</p></div>';

            startStream();
        }

        function startStream() {
            if (eventSource) {
                eventSource.close();
            }

            eventSource = new EventSource('/stream?category=' + currentCategory);
            
            eventSource.onopen = () => {
                document.getElementById('status').innerHTML = 
                    '<span class="pulse-dot w-2 h-2 bg-green-500 rounded-full"></span>' +
                    '<span class="text-green-400">Live</span>';
            };

            eventSource.onmessage = (event) => {
                const story = JSON.parse(event.data);
                addStory(story);
            };

            eventSource.onerror = () => {
                document.getElementById('status').innerHTML = 
                    '<span class="w-2 h-2 bg-red-500 rounded-full"></span>' +
                    '<span class="text-red-400">Reconnecting...</span>';
            };
        }

        function addStory(story) {
            stories.unshift(story);
            if (stories.length > 50) stories.pop();
            updateStats();
            renderStories();
        }

        function updateStats() {
            document.getElementById('storyCount').textContent = stories.length;
            const total = stories.reduce((sum, s) => sum + s.Score, 0);
            document.getElementById('totalScore').textContent = total.toLocaleString();
            document.getElementById('avgScore').textContent = stories.length > 0 
                ? Math.round(total / stories.length) : 0;
        }

        function renderStories() {
            const container = document.getElementById('stories');
            container.innerHTML = stories.map((story, i) => createStoryCard(story, i === 0)).join('');
        }

        function createStoryCard(story, isNew) {
            const scoreColor = story.Score > 100 ? 'text-hn-orange' : 
                              story.Score > 50 ? 'text-yellow-400' : 'text-gray-400';
            
            const link = story.URL || story.HNLink;
            const newBadge = isNew ? '<span class="px-2 py-0.5 bg-green-500/20 text-green-400 text-xs rounded-full">NEW</span>' : '';
            
            return '<div class="story-card bg-gray-900 rounded-xl p-4 border border-gray-800 hover:border-gray-700 transition-all">' +
                '<div class="flex gap-4">' +
                    '<div class="flex flex-col items-center min-w-[50px]">' +
                        '<div class="text-2xl font-bold ' + scoreColor + '">' + story.Score + '</div>' +
                        '<div class="text-xs text-gray-600">points</div>' +
                    '</div>' +
                    '<div class="flex-1 min-w-0">' +
                        '<div class="flex items-start gap-2 mb-1">' +
                            newBadge +
                            '<a href="' + link + '" target="_blank" class="text-white hover:text-hn-orange font-medium line-clamp-2 transition-colors">' + 
                                escapeHtml(story.Title) + 
                            '</a>' +
                        '</div>' +
                        '<div class="text-sm text-gray-500 mb-2">' +
                            '<span class="text-hn-orange">' + escapeHtml(story.Domain) + '</span>' +
                        '</div>' +
                        '<div class="flex flex-wrap items-center gap-3 text-xs text-gray-500">' +
                            '<span>by <span class="text-gray-400">' + escapeHtml(story.By) + '</span></span>' +
                            '<span>•</span>' +
                            '<span>' + escapeHtml(story.TimeAgo) + '</span>' +
                            '<span>•</span>' +
                            '<a href="' + story.HNLink + '" target="_blank" class="hover:text-hn-orange transition-colors">' +
                                '💬 ' + story.Comments + ' comments</a>' +
                        '</div>' +
                    '</div>' +
                '</div>' +
            '</div>';
        }

        function escapeHtml(text) {
            if (!text) return '';
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }

        // Start streaming on load
        startStream();
    </script>
</body>
</html>`
