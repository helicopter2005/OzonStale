package worker

import (
	"context"
	"log"
	"time"
)

type assignmentService interface {
	Wakeups() <-chan struct{}
	AssignNext(context.Context) (bool, error)
}

type Dispatcher struct{ service assignmentService }

func NewDispatcher(service assignmentService) *Dispatcher { return &Dispatcher{service: service} }
func (w *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil {
			ok, err := w.service.AssignNext(ctx)
			if err != nil {
				log.Printf("назначение доставки: %v", err)
				break
			}
			if !ok {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-w.service.Wakeups():
		}
	}
}
