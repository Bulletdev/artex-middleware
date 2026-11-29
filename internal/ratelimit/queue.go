package ratelimit

import "context"

type ScanQueue struct {
	sem          chan struct{}
	maxConcurrent int
}

func NewScanQueue(maxConcurrent int) *ScanQueue {
	return &ScanQueue{
		sem:          make(chan struct{}, maxConcurrent),
		maxConcurrent: maxConcurrent,
	}
}

func (q *ScanQueue) Acquire(ctx context.Context) error {
	select {
	case q.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *ScanQueue) Release() {
	<-q.sem
}

func (q *ScanQueue) InFlight() int {
	return len(q.sem)
}

func (q *ScanQueue) MaxConcurrent() int {
	return q.maxConcurrent
}
