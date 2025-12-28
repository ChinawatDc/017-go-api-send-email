package queue

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/ChinawatDc/017-go-api-send-email/internal/mail"
)

type InmemQueue struct {
	ch     chan mail.EmailRequest
	wg     sync.WaitGroup
	mailer mail.Mailer
}

func NewInmemQueue(mailer mail.Mailer, buffer int) *InmemQueue {
	if buffer <= 0 {
		buffer = 100
	}
	return &InmemQueue{
		ch:     make(chan mail.EmailRequest, buffer),
		mailer: mailer,
	}
}

func (q *InmemQueue) Start(workers int) {
	if workers <= 0 {
		workers = 1
	}
	for i := 0; i < workers; i++ {
		q.wg.Add(1)
		go func(id int) {
			defer q.wg.Done()
			for job := range q.ch {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				_, err := q.mailer.Send(ctx, job)
				cancel()
				if err != nil {
					log.Printf("[mail-worker-%d] send failed: %v", id, err)
				}
			}
		}(i + 1)
	}
}

func (q *InmemQueue) Stop() {
	close(q.ch)
	q.wg.Wait()
}

func (q *InmemQueue) Enqueue(req mail.EmailRequest) {
	select {
	case q.ch <- req:
	default:
		// queue เต็ม -> drop หรือทำ policy เองได้
		log.Printf("[mail-queue] buffer full, dropping email to=%v subject=%s", req.To, req.Subject)
	}
}
