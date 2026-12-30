package main

import (
	"fmt"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"log"
	"math/rand/v2"
	"strings"

	"time"
)

const prompt = "PS E:\\src\\orbit> "
const (
	cyan  = 0x73dafa
	green = 0x91e5ad
	gray  = 0xbac6d8
	gold  = 0xffcf79
)

type line struct {
	s     string
	color uint32
}
type terminal struct {
	history []line
	player

	paused bool
	next   time.Time
}

var scenes = []string{
	"git status -sb|## feat/cache...origin/feat/cache| M internal/cache/store.go| M internal/cache/store_test.go",
	"git diff --stat| internal/cache/store.go        18 +++++++++++-------| internal/cache/store_test.go   24 ++++++++++++++++++++++++| 2 files changed, 35 insertions(+), 7 deletions(-)",
	"git log -4 --oneline|a9e11bc (HEAD -> feat/cache) add request coalescing|81c2a03 fix: release idle connections|2de5f99 test: cover empty keys|176ab12 chore: refresh go modules",
	"go test -v ./internal/cache -count=1|=== RUN   TestStoreTTL|--- PASS: TestStoreTTL (0.04s)|=== RUN   TestConcurrentReaders|--- PASS: TestConcurrentReaders (0.12s)|PASS|ok      orbit/internal/cache   0.166s",
	"go test ./...|?       orbit/cmd/api          [no test files]|ok      orbit/internal/http    (cached)|ok      orbit/internal/cache   0.163s|ok      orbit/internal/queue   (cached)",
	"go build -o bin/api.exe ./cmd/api|",
	"go test -bench=. -benchmem ./internal/cache|goos: windows|goarch: amd64|pkg: orbit/internal/cache|BenchmarkGet-16       20371632      56.21 ns/op       0 B/op     0 allocs/op|PASS|ok      orbit/internal/cache   1.332s",
	"rg -n 'func ' internal/cache/store.go|18:func NewStore(ttl time.Duration) *Store {|32:func (s *Store) Get(key string) ([]byte, bool) {|51:func (s *Store) Close() error {",
	"Get-Content internal/cache/store.go -TotalCount 8|package cache||import (|    \"sync\"|    \"time\"|)||type Store struct {",
	"docker compose ps|NAME           IMAGE           STATUS          PORTS|orbit-db-1     postgres:16     Up 3 hours      5432/tcp|orbit-cache-1  redis:7         Up 3 hours      6379/tcp|orbit-api-1    orbit-api       Up 2 hours      0.0.0.0:8080->8080/tcp",
	"docker compose exec cache redis-cli INFO memory|# Memory|used_memory:5242880|used_memory_human:5.00M|mem_fragmentation_ratio:1.08",
	"Invoke-RestMethod http://localhost:8080/health||status   database   redis   version|------   --------   -----   -------|ok       ready      ready   a9e11bc",
	"npm --prefix web run build|> orbit-web@1.4.0 build|> tsc -b && vite build|vite building for production...|transforming...|1248 modules transformed.|dist/index.html                  0.73 kB|dist/assets/main-A9f22.js      182.36 kB|built in 1.82s",
	"go vet ./...|",
	"Get-ChildItem .\\internal -Directory -Name|cache|http|queue",
}

func logs() []string {
	n := 12 + rand.IntN(22)
	q := []string{fmt.Sprintf("docker compose logs --tail %d api", n)}
	paths := strings.Fields("/health /v1/orders /v1/users/me /metrics /v1/search?q=go /v1/feed")
	now := time.Now()
	for i := 0; i < n; i++ {
		ms := rand.IntN(85) + 1
		level := "INFO"
		if ms > 80 {
			level = "WARN"
			ms += 300
		}
		q = append(q, fmt.Sprintf("api-1  | %s  %s  GET %-18s 200  %4dms  trace=%08x", now.Add(time.Duration(i-n)*173*time.Millisecond).Format("15:04:05.000"), level, paths[rand.IntN(len(paths))], ms, rand.Uint32()))
	}
	return q
}
func (t *terminal) push(l line) {
	if len(t.history) >= 180 {
		t.history = t.history[1:]
	}
	t.history = append(t.history, l)
}

func main() {
	awake, release := keepAwake()
	defer release()
	title := "BusyShell  |  PowerShell Demo  |  Display awake"
	if !awake {
		title = "BusyShell  |  Keep awake unavailable"
	}
	t := terminal{}
	q := logs()
	t.push(line{prompt + q[0], cyan})
	for _, s := range q[1:] {
		t.push(line{s, gray})
	}

	inv := new(app.Invalidator)
	var timer *time.Timer
	err := app.RunCanvas(app.Config{Title: title, Width: 960, Height: 600, MinWidth: 520, MinHeight: 260, Invalidator: inv,
		OnKey: func(e gfx.KeyEvent) gfx.EventResult {
			if e.Key == gfx.KeySpace && !e.Release && !e.Repeat {
				t.paused = !t.paused
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			return gfx.EventResult{}
		},
		Paint: func(c *gfx.Canvas, z gfx.Size) {
			if !t.paused {
				if !time.Now().Before(t.next) {
					t.step()
				}
				if timer == nil {
					timer = time.AfterFunc(time.Until(t.next), inv.Invalidate)
				} else {
					timer.Reset(time.Until(t.next))
				}
			}
			c.Fill(gfx.Rect{Width: z.Width, Height: z.Height}, gfx.RGB24(0x0c111b))
			draw := func(x, y float32, s string, color uint32, size float32) {
				c.Label(s, gfx.Rect{X: x, Y: y, Width: z.Width - x - 8, Height: 21}, gfx.TextStyle{Size: size, Mono: true, Color: gfx.RGB24(color)})
			}
			start := max(0, len(t.history)-int((z.Height-48)/21))
			for i, l := range t.history[start:] {
				if start+i == len(t.history)-1 && t.typing {
					l.s += "_"
				}
				draw(16, 9+float32(i)*21, l.s, l.color, 15)
			}
			c.Fill(gfx.Rect{Y: z.Height - 29, Width: z.Width, Height: 29}, gfx.RGB24(0x192539))
			draw(16, z.Height-25, "PS 7.4   /   orbit   /   feat/cache", cyan, 13)
			state := "RUNNING   [SPACE] Pause"
			if t.paused {
				state = "PAUSED   [SPACE] Resume"
			}
			draw(z.Width-208, z.Height-25, state, green, 13)
		}}, new(gfx.Canvas))
	if err != nil {
		log.Fatal(err)
	}
}
