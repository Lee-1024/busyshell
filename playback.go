package main

import (
	_ "embed"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

//go:embed scripts.txt
var scripts string

//go:embed conversations.txt
var conversations string

type bag struct {
	items []string
	order []int
}

func (b *bag) pick() string {
	if len(b.order) == 0 {
		b.order = rand.Perm(len(b.items))
	}
	s := b.items[b.order[0]]
	b.order = b.order[1:]
	return s
}

type player struct {
	code, ops, commands, streams, chats bag
	turn                                int
	pending                             []line
	typing                              bool
}

func (p *player) init() {
	for _, chat := range strings.Split(strings.TrimSpace(strings.ReplaceAll(conversations, "\r", "")), "\n---\n") {
		p.chats.items = append(p.chats.items, "$ orbit-ai chat\n"+chat+"\n  [session complete]")
	}
	for _, s := range strings.Split(strings.TrimSpace(strings.ReplaceAll(scripts, "\r", "")), "\n---\n") {
		if strings.HasPrefix(s, "$ @'") {
			p.code.items = append(p.code.items, s)
		} else {
			p.ops.items = append(p.ops.items, s)
		}
	}
	for _, s := range scenes {
		p.commands.items = append(p.commands.items, "$ "+strings.ReplaceAll(s, "|", "\n"))
	}
	p.streams.items = strings.Split(strings.TrimSpace(streams), "\n")
}

const streams = `
worker dequeued job=# queue=exports attempt=1|completed job=# elapsed=#ms|WARN retry scheduled backoff=#ms
postgres duration: # ms SELECT * FROM orders WHERE id = #|checkpoint complete: wrote # buffers|autovacuum: removed # dead tuples
redis Background saving started by pid #|DB saved on disk|# keys sampled, # expired
kafka fetched batch offset=# records=#|partition assigned: orders-#|commit offset=# group=orbit
nginx GET /assets/app.js HTTP/1.1 304 0|POST /v1/orders HTTP/2 201 #|GET /images/#.webp HTTP/2 200 # bytes
grpc method=Catalog.List code=OK elapsed=#us|method=Cart.Add code=OK elapsed=#us|WARN deadline exceeded after #ms
scheduler cron tick pending=#|cleanup finished deleted=#|snapshot queued id=run-#
search indexed doc=# shard=primary|refresh complete took=#ms|query matched # documents
web [vite] hmr update /src/App.tsx|[vite] page reload index.html|[vite] transformed # modules
metrics scraped target=api:9090 samples=#|flushed # series|compaction finished blocks=#
mail delivered message=# transport=smtp|queued template=welcome id=#|WARN deferred retry in #s
cdn HIT /fonts/mono.woff2 age=#|MISS /avatar/#.png origin=#ms|PURGE /static/#.css
etl extracted # rows from orders|normalized # events|wrote part-#.parquet
gateway route=/feed upstream=api:8080 time=#ms|GET /health 200 #us|WARN upstream slow request=# 
socket connected client=#|broadcast channel=feed subscribers=#|heartbeat client=# rtt=#ms
storage PUT /reports/#.csv 201 #KB|GET /media/#.jpg 200 #KB|multipart upload complete parts=#
tracer received # spans|exported # traces to collector|batch flushed bytes=#
billing invoice=# state=paid|reconciled # entries|event=receipt.created id=#
cache HIT key=profile:#|MISS key=feed:#|evicted # entries policy=lru
`

func (p *player) stream() string {
	name, body, _ := strings.Cut(p.streams.pick(), " ")
	choices := strings.Split(body, "|")
	n := 10 + rand.IntN(22)
	now := time.Now()
	rows := []string{fmt.Sprintf("$ docker compose logs --tail %d %s", n, name)}
	for i := 0; i < n; i++ {
		msg := choices[rand.IntN(len(choices))]
		for strings.Contains(msg, "#") {
			msg = strings.Replace(msg, "#", fmt.Sprint(1+rand.IntN(970)), 1)
		}
		rows = append(rows, fmt.Sprintf("%-12s | %s  %s", name+"-1", now.Add(time.Duration(i-n)*321*time.Millisecond).Format("15:04:05.000"), msg))
	}
	return strings.Join(rows, "\n")
}
func (p *player) script() string {
	if len(p.code.items) == 0 {
		p.init()
	}
	p.turn++
	switch p.turn % 7 {
	case 1:
		return p.chats.pick()
	case 6:
		return p.code.pick()
	case 2, 5:
		return p.stream()
	case 3, 0:
		return p.commands.pick()
	default:
		return p.ops.pick()
	}
}

const (
	purple   = 0xc6a5ff
	question = 0xffda8b
	answer   = 0x83e6cc
	snippet  = 0xb2bcff
)

func parse(script string) []line {
	var result []line
	code := false
	for _, s := range strings.Split(script, "\n") {
		color := uint32(gray)
		switch {
		case code:
			code = !strings.HasPrefix(s, "'@")
			s = ">> " + s
			color = purple
		case strings.HasPrefix(s, "$ "):
			code = s == "$ @'"
			s = prompt + s[2:]
			color = cyan
		case strings.HasPrefix(s, "? "):
			s = "You > " + s[2:]
			color = question
		case strings.HasPrefix(s, "! "):
			s = " AI > " + s[2:]
			color = answer
		case s == ">" || strings.HasPrefix(s, "> "):
			s = "    | " + strings.TrimPrefix(s[1:], " ")
			color = snippet
		case strings.Contains(s, "WARN"):
			color = gold
		case strings.Contains(s, "FAIL") || strings.HasPrefix(s, "-") && !strings.HasPrefix(s, "--") || strings.HasPrefix(s, "E   ") || strings.HasPrefix(s, "curl:"):
			color = 0xff808e
		case strings.Contains(s, "PASS") || strings.HasPrefix(s, "ok ") || strings.Contains(s, " 200 ") || strings.HasPrefix(s, "+") || strings.Contains(s, "passed"):
			color = green
		}
		result = append(result, line{s, color})
	}
	return result
}
func (t *terminal) step() {
	if len(t.pending) == 0 {
		t.pending = parse(t.script())
	}
	l := t.pending[0]
	delay := 22 + rand.IntN(58)

	prefix := 0
	switch l.color {
	case cyan:
		prefix = len(prompt)
	case purple:
		prefix = 3
	case question, answer, snippet:
		prefix = 6
	}
	if prefix > 0 {
		if !t.typing {
			t.push(line{l.s[:prefix], l.color})
		}
		last := &t.history[len(t.history)-1]
		n := 1 + rand.IntN(2)
		switch l.color {
		case purple:
			n += 2
		case answer, snippet:
			n += 2
			delay = 55 + rand.IntN(60)
		}
		rest := l.s[len(last.s):]
		for pos := range rest {
			if n == 0 {
				rest = rest[:pos]
				break
			}
			n--
		}
		last.s += rest
		t.typing = last.s != l.s
		if !t.typing {
			delay = 155
			if l.color == question {
				delay = 650
			}
			if l.color == answer {
				delay = 340
			}
		}
	} else {
		t.push(l)
	}
	if !t.typing {
		t.pending = t.pending[1:]
	}
	if len(t.pending) == 0 {
		delay = 350
	}
	t.next = time.Now().Add(time.Duration(delay) * time.Millisecond)
}
